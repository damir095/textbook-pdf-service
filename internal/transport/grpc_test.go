package transport

import (
	"context"
	"strings"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"textbook/api"
	"textbook/internal/models"
	"textbook/internal/services"
)

func TestDocumentsValidateAtBoundary(t *testing.T) {
	server := DocumentsServer{}
	ctx := context.Background()
	_, err := server.UploadDocument(ctx, &api.Upload{Pdf: []byte("not PDF")})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatal(err)
	}
	_, err = server.UploadDocument(ctx, &api.Upload{Pdf: make([]byte, maxPDF+1)})
	if status.Code(err) != codes.ResourceExhausted {
		t.Fatal(err)
	}
	if _, err := server.GetDocumentStatus(ctx, &api.DocumentID{Id: "../x"}); status.Code(err) != codes.InvalidArgument {
		t.Fatal(err)
	}
	if _, err := server.GetDocumentFile(ctx, nil); status.Code(err) != codes.InvalidArgument {
		t.Fatal(err)
	}
	if _, err := server.GetDocumentText(ctx, &api.PageRange{Id: strings.Repeat("a", 64), First: 1, Last: 101}); status.Code(err) != codes.InvalidArgument {
		t.Fatal(err)
	}
}

type persistedDocument struct {
	services.DocumentStore
}

func (persistedDocument) Status(_ context.Context, id string) (models.DocumentStatus, error) {
	if id == strings.Repeat("a", 64) {
		return models.DocumentStatus{Status: "done", PagesTotal: 2, PagesReady: 2}, nil
	}
	return models.DocumentStatus{}, models.ErrNotFound
}

type pdfMemory struct{}

func (pdfMemory) Save(_ context.Context, id string, _ []byte) (string, int32, error) {
	return id + ".pdf", 2, nil
}
func (pdfMemory) Read(context.Context, string) ([]byte, error) {
	return []byte("%PDF-test"), nil
}

type documentRegistration struct {
	persistedDocument
}

func (documentRegistration) Add(context.Context, string, string, int32, bool) error { return nil }

type cachedPage struct{}

func (cachedPage) Get(_ context.Context, _ string, n int32) *models.Page {
	return &models.Page{Number: n, CleanText: "Очистка", Cleaned: true}
}
func (cachedPage) Put(context.Context, string, models.Page) {}

func TestDocumentsMapResultsAndErrors(t *testing.T) {
	ctx := context.Background()
	id := &api.DocumentID{Id: strings.Repeat("a", 64)}
	server := DocumentsServer{Service: &services.Documents{Store: documentRegistration{}, Files: pdfMemory{}, Cache: cachedPage{}}}
	uploaded, err := server.UploadDocument(ctx, &api.Upload{Pdf: []byte("%PDF-test")})
	if err != nil || len(uploaded.Id) != 64 {
		t.Fatal(uploaded, err)
	}
	state, err := server.GetDocumentStatus(ctx, id)
	if err != nil || state.PagesReady != 2 || state.Status != "done" {
		t.Fatal(state, err)
	}
	file, err := server.GetDocumentFile(ctx, id)
	if err != nil || string(file.Pdf) != "%PDF-test" {
		t.Fatal(file, err)
	}
	pages, err := server.GetDocumentText(ctx, &api.PageRange{Id: id.Id, First: 1, Last: 2})
	if err != nil || len(pages.Pages) != 2 || pages.Pages[1].CleanText != "Очистка" {
		t.Fatal(pages, err)
	}
	if _, err := server.GetDocumentText(ctx, &api.PageRange{Id: id.Id, First: 2, Last: 3}); status.Code(err) != codes.OutOfRange {
		t.Fatal(err)
	}
	if _, err := server.GetDocumentStatus(ctx, &api.DocumentID{Id: strings.Repeat("b", 64)}); status.Code(err) != codes.NotFound {
		t.Fatal(err)
	}
}

type pageRepository struct {
	services.PageStore
}

func (pageRepository) List(_ context.Context, _ string, first, last int32) ([]models.Page, error) {
	return []models.Page{{Number: first, CleanText: "Готово", Cleaned: true}}, nil
}

type rpcLoopback struct {
	server CleaningServer
}

func (c rpcLoopback) GetPages(ctx context.Context, request *api.PageRange, _ ...grpc.CallOption) (*api.PageList, error) {
	return c.server.GetPages(ctx, request)
}

func TestCleaningBoundaryRoundTrip(t *testing.T) {
	server := CleaningServer{Service: &services.Cleaning{Store: pageRepository{}}}
	client := CleaningClient{Client: rpcLoopback{server: server}}
	ctx := context.Background()
	original := models.PageRange{ID: strings.Repeat("a", 64), First: 1, Last: 1}
	pages, err := client.ReadPages(ctx, original)
	if err != nil || len(pages) != 1 || pages[0].Number != 1 || !pages[0].Cleaned || pages[0].CleanText != "Готово" {
		t.Fatal(pages, err)
	}
	if _, err := client.ReadPages(ctx, models.PageRange{}); status.Code(err) != codes.InvalidArgument {
		t.Fatal(err)
	}
}
