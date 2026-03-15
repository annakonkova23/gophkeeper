package service

import (
	"context"

	"github.com/konkovaanna23/gophkeeper/internal/repository"
	pb "github.com/konkovaanna23/gophkeeper/pkg/keeperservice"
)

type StorageService struct {
	pb.UnimplementedAuthServiceServer
	repo repository.StoreRepository
}

func NewStorageService(repo repository.StoreRepository) *StorageService {
	return NewStorageService()
}

func (s *StorageService) SetAuthInfo(ctx context.Context, pb)
