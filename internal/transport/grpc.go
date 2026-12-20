package transport

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"textbook/api"
	"textbook/internal/models"
	"textbook/internal/services"
)

type DocumentsServer struct {
	api.UnimplementedDocumentsServer
	Service *services.Documents
}

func (s DocumentsServer) UploadDocument(ctx context.Context, req *api.Upload) (*api.DocumentID, error) {
	pdf := req.GetPdf()
	if err := validateUpload(pdf); err != nil {
		return nil, err
	}
	id, err := s.Service.UploadDocument(ctx, pdf, req.GetForceOcr())
	if err != nil {
		return nil, rpcError(err)
	}
	return &api.DocumentID{Id: id}, nil
}

func (s DocumentsServer) GetDocumentStatus(ctx context.Context, req *api.DocumentID) (*api.DocumentStatus, error) {
	id := req.GetId()
	if err := validateID(id); err != nil {
		return nil, err
	}
	result, err := s.Service.GetDocumentStatus(ctx, id)
	if err != nil {
		return nil, rpcError(err)
	}
	return &api.DocumentStatus{
		Status: result.Status, PagesReady: result.PagesReady, PagesTotal: result.PagesTotal, Error: result.Error,
	}, nil
}

func (s DocumentsServer) GetDocumentFile(ctx context.Context, req *api.DocumentID) (*api.PdfFile, error) {
	id := req.GetId()
	if err := validateID(id); err != nil {
		return nil, err
	}
	data, err := s.Service.GetDocumentFile(ctx, id)
	if err != nil {
		return nil, rpcError(err)
	}
	return &api.PdfFile{Pdf: data}, nil
}

func (s DocumentsServer) GetDocumentText(ctx context.Context, req *api.PageRange) (*api.PageList, error) {
	query, err := validateRange(req)
	if err != nil {
		return nil, err
	}
	pages, err := s.Service.GetDocumentText(ctx, query)
	if err != nil {
		return nil, rpcError(err)
	}
	return pageList(pages), nil
}

type CleaningServer struct {
	api.UnimplementedCleaningServer
	Service *services.Cleaning
}

func (s CleaningServer) GetPages(ctx context.Context, req *api.PageRange) (*api.PageList, error) {
	query, err := validateRange(req)
	if err != nil {
		return nil, err
	}
	pages, err := s.Service.GetPages(ctx, query)
	if err != nil {
		return nil, rpcError(err)
	}
	return pageList(pages), nil
}

type CleaningClient struct {
	Client api.CleaningClient
}

func (c CleaningClient) ReadPages(ctx context.Context, q models.PageRange) ([]models.Page, error) {
	result, err := c.Client.GetPages(ctx, &api.PageRange{Id: q.ID, First: q.First, Last: q.Last})
	if err != nil {
		return nil, err
	}
	pages := make([]models.Page, 0, len(result.Pages))
	for _, p := range result.Pages {
		pages = append(pages, models.Page{
			Number: p.GetNumber(), Source: p.GetSource(), RawText: p.GetRawText(), CleanText: p.GetCleanText(), Cleaned: p.GetCleaned(),
		})
	}
	return pages, nil
}

func pageList(pages []models.Page) *api.PageList {
	list := &api.PageList{Pages: make([]*api.Page, 0, len(pages))}
	for _, p := range pages {
		list.Pages = append(list.Pages, &api.Page{
			Number: p.Number, Source: p.Source, RawText: p.RawText, CleanText: p.CleanText, Cleaned: p.Cleaned,
		})
	}
	return list
}

func rpcError(err error) error {
	switch {
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "запрос отменён")
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "истекло время ожидания")
	case errors.Is(err, models.ErrInvalidPDF):
		return status.Error(codes.InvalidArgument, models.ErrInvalidPDF.Error())
	case errors.Is(err, models.ErrNotFound):
		return status.Error(codes.NotFound, models.ErrNotFound.Error())
	case errors.Is(err, models.ErrPageOutOfRange):
		return status.Error(codes.OutOfRange, models.ErrPageOutOfRange.Error())
	case errors.Is(err, models.ErrUnavailable):
		return status.Error(codes.Unavailable, models.ErrUnavailable.Error())
	default:
		return status.Error(codes.Internal, "ошибка обработки документа")
	}
}
