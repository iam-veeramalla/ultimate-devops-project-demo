package main

import (
	"context"
	"testing"

	pb "github.com/opentelemetry/opentelemetry-demo/src/product-catalog/genproto/oteldemo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestProductCatalog(t *testing.T) {
	previousCatalog := catalog

	catalog = []*pb.Product{
		{Id: "test-1", Name: "Telescope", Description: "Optical instrument"},
		{Id: "test-2", Name: "Camera", Description: "Includes tripod"},
	}

	t.Cleanup(func() {
		catalog = previousCatalog
	})

	ctx := context.Background()
	svc := &productCatalog{}

	t.Run("ListProducts", func(t *testing.T) {
		result, err := svc.ListProducts(ctx, &pb.Empty{})
		if err != nil || len(result.GetProducts()) != 2 {
			t.Fatalf("Expected two products, got %v, error: %v", result, err)
		}
	})

	t.Run("GetExistingProduct", func(t *testing.T) {
		result, err := svc.GetProduct(ctx, &pb.GetProductRequest{Id: "test-1"})
		if err != nil || result.GetId() != "test-1" {
			t.Fatalf("Unexpected result: %v, error: %v", result, err)
		}
	})

	t.Run("GetMissingProduct", func(t *testing.T) {
		_, err := svc.GetProduct(ctx, &pb.GetProductRequest{Id: "missing"})
		if status.Code(err) != codes.NotFound {
			t.Fatalf("Expected NotFound, got %v", err)
		}
	})

	t.Run("SearchByName", func(t *testing.T) {
		result, err := svc.SearchProducts(ctx, &pb.SearchProductsRequest{
			Query: "TELESCOPE",
		})
		if err != nil || len(result.GetResults()) != 1 {
			t.Fatalf("Expected one matching product: %v, error: %v", result, err)
		}
	})

	t.Run("SearchByDescription", func(t *testing.T) {
		result, err := svc.SearchProducts(ctx, &pb.SearchProductsRequest{
			Query: "tripod",
		})
		if err != nil || len(result.GetResults()) != 1 {
			t.Fatalf("Expected one matching product: %v, error: %v", result, err)
		}
	})

	t.Run("SearchNoMatch", func(t *testing.T) {
		result, err := svc.SearchProducts(ctx, &pb.SearchProductsRequest{
			Query: "nonexistent",
		})
		if err != nil || len(result.GetResults()) != 0 {
			t.Fatalf("Expected no matching products: %v, error: %v", result, err)
		}
	})
}