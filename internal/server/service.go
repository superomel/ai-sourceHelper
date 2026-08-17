package server

import (
	"context"
	"errors"
	"strings"

	sourcev1 "github.com/superomel/ai-sourcehelper/internal/api/sourcehelper/v1"
	"github.com/superomel/ai-sourcehelper/internal/source"
	"github.com/superomel/ai-sourcehelper/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type SourceService struct {
	sourcev1.UnimplementedSourceServiceServer
	store store.SourceStore
}

func NewSourceService(store store.SourceStore) *SourceService {
	return &SourceService{store: store}
}

func (s *SourceService) ListSources(context.Context, *sourcev1.ListSourcesRequest) (*sourcev1.ListSourcesResponse, error) {
	entries, err := s.store.List()
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	response := &sourcev1.ListSourcesResponse{
		Entries: make([]*sourcev1.SourceEntry, 0, len(entries)),
	}
	for _, entry := range entries {
		response.Entries = append(response.Entries, toProtoEntry(entry))
	}
	return response, nil
}

func (s *SourceService) GetSource(_ context.Context, request *sourcev1.GetSourceRequest) (*sourcev1.GetSourceResponse, error) {
	idOrName := strings.TrimSpace(request.GetIdOrName())
	if idOrName == "" {
		return nil, status.Error(codes.InvalidArgument, "id_or_name is required")
	}

	entry, err := s.store.Get(idOrName)
	if err != nil {
		return nil, rpcError(err)
	}
	return &sourcev1.GetSourceResponse{Entry: toProtoEntry(entry)}, nil
}

func (s *SourceService) AddSource(_ context.Context, request *sourcev1.AddSourceRequest) (*sourcev1.AddSourceResponse, error) {
	if request.GetEntry() == nil {
		return nil, status.Error(codes.InvalidArgument, "entry is required")
	}

	entry := fromProtoEntry(request.GetEntry())
	if err := s.store.Add(entry); err != nil {
		return nil, rpcError(err)
	}
	return &sourcev1.AddSourceResponse{Entry: toProtoEntry(entry)}, nil
}

func (s *SourceService) RemoveSource(_ context.Context, request *sourcev1.RemoveSourceRequest) (*sourcev1.RemoveSourceResponse, error) {
	idOrName := strings.TrimSpace(request.GetIdOrName())
	if idOrName == "" {
		return nil, status.Error(codes.InvalidArgument, "id_or_name is required")
	}

	if err := s.store.Remove(idOrName); err != nil {
		return nil, rpcError(err)
	}
	return &sourcev1.RemoveSourceResponse{}, nil
}

func toProtoEntry(entry source.Entry) *sourcev1.SourceEntry {
	return &sourcev1.SourceEntry{
		Id:   entry.ID,
		Name: entry.Name,
		Path: entry.Path,
	}
}

func fromProtoEntry(entry *sourcev1.SourceEntry) source.Entry {
	return source.Entry{
		ID:   entry.GetId(),
		Name: entry.GetName(),
		Path: entry.GetPath(),
	}
}

func rpcError(err error) error {
	switch {
	case errors.Is(err, store.ErrEntryNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, store.ErrDuplicateEntry):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, source.ErrEmptyID), errors.Is(err, source.ErrEmptyName), errors.Is(err, source.ErrEmptyPath):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
