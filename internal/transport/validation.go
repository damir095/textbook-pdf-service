package transport

import (
	"bytes"
	"encoding/hex"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"textbook/api"
	"textbook/internal/models"
)

const maxPDF = 32 << 20

func validateUpload(pdf []byte) error {
	if len(pdf) > maxPDF {
		return status.Error(codes.ResourceExhausted, "PDF больше 32 МиБ")
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		return status.Error(codes.InvalidArgument, "ожидается файл PDF")
	}
	return nil
}

func validateID(id string) error {
	_, err := hex.DecodeString(id)
	if len(id) != 64 || err != nil || id != strings.ToLower(id) {
		return status.Error(codes.InvalidArgument, "неверный идентификатор")
	}
	return nil
}

func validateRange(req *api.PageRange) (models.PageRange, error) {
	query := models.PageRange{ID: req.GetId(), First: req.GetFirst(), Last: req.GetLast()}
	if validateID(query.ID) != nil || query.First < 1 || query.Last < query.First || query.Last-query.First >= 100 {
		return models.PageRange{}, status.Error(codes.InvalidArgument, "нужен идентификатор и диапазон от 1 до 100 страниц")
	}
	return query, nil
}
