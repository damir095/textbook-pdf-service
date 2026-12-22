package bootstrap

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"textbook/api"
	"textbook/config"
	"textbook/internal/consumer"
	"textbook/internal/messaging"
	"textbook/internal/producer"
	"textbook/internal/services"
	"textbook/internal/storage"
	"textbook/internal/transport"
	"time"
)

const messageSize = 48 << 20

func serve(ctx context.Context, addr string, register func(*grpc.Server)) error {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	server := grpc.NewServer(grpc.MaxRecvMsgSize(messageSize), grpc.MaxSendMsgSize(messageSize))
	register(server)
	go func() { <-ctx.Done(); server.Stop() }()
	return server.Serve(listener)
}
func client(address string) (*grpc.ClientConn, error) {
	return grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(messageSize), grpc.MaxCallSendMsgSize(messageSize)))
}
func Run(parent context.Context, role string) error {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	db, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer db.Close()
	if err = db.PingContext(ctx); err != nil {
		return err
	}
	broker := config.Value("KAFKA_ADDR", "kafka:9092")
	bus := producer.New(broker)
	defer bus.Writer.Close()
	errs := make(chan error, 8)
	start := func(fn func() error) { go func() { errs <- fn() }() }
	if role == "cleaning" {
		service := &services.Cleaning{Store: storage.Pages{DB: db}, Bus: bus}
		start(func() error {
			return consumer.Run(ctx, broker, messaging.Recognition, "cleaning-pages", service.Handle)
		})
		start(func() error {
			return serve(ctx, config.Value("GRPC_LISTEN", ":50052"), func(s *grpc.Server) {
				api.RegisterCleaningServer(s, transport.CleaningServer{Service: service})
			})
		})
	} else {
		if _, err = db.ExecContext(ctx, "ALTER TABLE documents ADD COLUMN IF NOT EXISTS force_ocr boolean NOT NULL DEFAULT false"); err != nil {
			return fmt.Errorf("migrate document OCR mode: %w", err)
		}
		directory := config.Value("PDF_DIR", "/files")
		if err = os.MkdirAll(directory, 0755); err != nil {
			return err
		}
		cl, err := client(config.Value("CLEANING_ADDR", "cleaning:50052"))
		if err != nil {
			return err
		}
		defer cl.Close()
		rc := redis.NewClient(&redis.Options{Addr: config.Value("REDIS_ADDR", "redis:6379"), MaxRetries: -1, DialTimeout: 300 * time.Millisecond, ReadTimeout: 300 * time.Millisecond})
		defer rc.Close()
		store := storage.Documents{DB: db}
		cleaning := transport.CleaningClient{Client: api.NewCleaningClient(cl)}
		s := &services.Documents{
			Store: store, Files: storage.Files{Directory: directory}, Cache: storage.Cache{Client: rc},
			ReadPages: cleaning.ReadPages, Bus: bus,
		}
		for _, topic := range []string{messaging.Recognition, messaging.Cleaned, messaging.Failed} {
			start(func() error { return consumer.Run(ctx, broker, topic, "documents-status", s.TrackProgress) })
		}
		start(func() error {
			tick := time.NewTicker(400 * time.Millisecond)
			defer tick.Stop()
			for {
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-tick.C:
					if err := s.Dispatch(ctx); err != nil {
						log.Print(err)
					}
				}
			}
		})
		start(func() error {
			return serve(ctx, config.Value("GRPC_LISTEN", ":50051"), func(server *grpc.Server) {
				api.RegisterDocumentsServer(server, transport.DocumentsServer{Service: s})
			})
		})
		local, err := client(config.Value("GATEWAY_GRPC_ADDR", "127.0.0.1:50051"))
		if err != nil {
			return err
		}
		defer local.Close()
		gateway := runtime.NewServeMux()
		if err = api.RegisterDocumentsHandler(ctx, gateway, local); err != nil {
			return err
		}
		router := http.NewServeMux()
		swagger, err := url.Parse(config.Value("SWAGGER_ADDR", "http://swagger:8080"))
		if err != nil {
			return err
		}
		router.Handle("/swagger/", httputil.NewSingleHostReverseProxy(swagger))
		router.Handle("GET /api/documents/{id}/searchable", transport.SearchablePDF(s, directory, config.Value("PDF_EXPORT_SCRIPT", "/app/searchable_pdf.py")))
		router.Handle("/api/", http.MaxBytesHandler(gateway, 46<<20))
		router.Handle("/", http.FileServer(http.Dir(config.Value("WEB_DIR", "web"))))
		server := &http.Server{Addr: config.Value("HTTP_LISTEN", ":8080"), Handler: router, ReadHeaderTimeout: 5 * time.Second}
		defer server.Close()
		start(server.ListenAndServe)
	}
	select {
	case <-ctx.Done():
		return nil
	case err := <-errs:
		if ctx.Err() != nil {
			return nil
		}
		return fmt.Errorf("%s: %w", role, err)
	}
}
