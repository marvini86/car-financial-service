package server

import (
	"github.com/marvini86/car-financial-service/internal/entity"
	"github.com/marvini86/car-financial-service/internal/handler"
	"github.com/marvini86/car-financial-service/internal/repository"
	"github.com/marvini86/car-financial-service/internal/service"
	pb "github.com/marvini86/car-service-protos/proto/financial"
	"google.golang.org/grpc"
)

type ServiceRegister struct {
	grpcServer *grpc.Server
}

func NewServiceRegister(server *grpc.Server) *ServiceRegister {
	return &ServiceRegister{grpcServer: server}
}

func (s *ServiceRegister) Register() {
	batchRepository := repository.NewBaseRepository[entity.BatchProcessing]()
	uow := repository.NewUnitOfWork()
	pb.RegisterFinancialServiceServer(s.grpcServer, handler.NewJobTaxHandler(service.NewJobTaxService(batchRepository, uow)))
}
