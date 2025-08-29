package handler

import (
	"github.com/marvini86/car-financial-service/internal/dto"
	"github.com/marvini86/car-financial-service/internal/service"
	pb "github.com/marvini86/car-service-protos/proto/financial"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"io"
	"log"
)

type JobTaxHandler struct {
	pb.UnimplementedFinancialServiceServer
	jobTaxService service.JobTaxService
}

func NewJobTaxHandler(service service.JobTaxService) *JobTaxHandler {
	return &JobTaxHandler{jobTaxService: service}
}

func (s *JobTaxHandler) ProcessOrderTax(stream pb.FinancialService_ProcessOrderTaxServer) error {
	for {
		req, err := stream.Recv()
		if err != nil {
			if err == io.EOF {
				log.Printf("Received EOF")
				break
			}
			return status.Error(codes.Internal, err.Error())
		}
		log.Printf("Received request: %v", req)

		response, err := s.jobTaxService.ProcessOrderTax(stream.Context(), dto.JobTaxRequestDto{
			CodeIntegration: req.CodeIntegration,
			TransactionId:   req.TransactionId,
			TotalValue:      req.TotalValue,
		})

		if err != nil {
			return status.Error(codes.Internal, err.Error())
		}

		jobTaxResponse := &pb.OrderTaxResponse{
			CodeIntegration: response.CodeIntegration,
			TransactionId:   response.TransactionId,
			Tax:             response.Tax,
		}

		if err = stream.Send(jobTaxResponse); err != nil {
			return status.Error(codes.Internal, err.Error())
		}

	}

	return nil
}
