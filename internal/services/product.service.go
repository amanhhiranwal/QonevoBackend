package services

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"qonevo-backend/internal/models"
	"qonevo-backend/internal/repositories"
)

type ProductService struct {
	repo      *repositories.ProductRepository
	s3Service *S3Service
}

func NewProductService(
	repo *repositories.ProductRepository,
	s3Service *S3Service,
) *ProductService {

	return &ProductService{
		repo:      repo,
		s3Service: s3Service,
	}
}

// =====================================
// Create Product
// =====================================

// func (s *ProductService) CreateProduct(
// 	product *models.Product,
// ) (int64, error) {

// 	product.Slug = generateSlug(
// 		product.Name,
// 	)

// 	// default active
// 	if !product.IsActive {
// 		product.IsActive = true
// 	}

// 	return s.repo.CreateProduct(
// 		product,
// 	)
// }

func (s *ProductService) CreateProduct(
	product *models.Product,
) (int64, error) {

	product.Slug = fmt.Sprintf(
		"%s-%d",
		generateSlug(product.Name),
		time.Now().UnixNano(),
	)

	if !product.IsActive {
		product.IsActive = true
	}

	return s.repo.CreateProduct(product)
}

// =====================================
// Create Product Specification
// =====================================

func (s *ProductService) CreateProductSpecification(
	specification *models.ProductSpecification,
) error {

	return s.repo.CreateProductSpecification(
		specification,
	)
}

// =====================================
// Create Product Image
// =====================================

func (s *ProductService) CreateProductImage(
	image *models.ProductImage,
) error {

	return s.repo.CreateProductImage(
		image,
	)
}

func (s *ProductService) GetProducts() (
	[]models.Product,
	error,
) {

	products, err := s.repo.GetProducts()

	if err != nil {
		return []models.Product{}, err
	}

	// Ensure empty array instead of null
	if products == nil {
		products = []models.Product{}
	}

	for i := range products {

		// =========================
		// LOAD IMAGES
		// =========================

		images, err := s.repo.GetProductImagesByProductID(
			products[i].ID,
		)

		if err != nil {
			return []models.Product{}, err
		}

		// Ensure empty array instead of null
		if images == nil {
			images = []models.ProductImage{}
		}

		products[i].Images = images

		// =========================
		// THUMBNAIL
		// =========================

		for _, image := range images {

			if image.IsPrimary {

				products[i].Thumbnail =
					&image.ImageURL

				break
			}
		}

		if products[i].Thumbnail == nil &&
			len(images) > 0 {

			products[i].Thumbnail =
				&images[0].ImageURL
		}

		// =========================
		// LOAD SPECIFICATIONS
		// =========================

		specifications, err :=
			s.repo.GetProductSpecificationsByProductID(
				products[i].ID,
			)

		if err != nil {
			return []models.Product{}, err
		}

		// Ensure empty array instead of null
		// if specifications == nil {
		// 	specifications = []models.ProductSpecification{}
		// }

		products[i].Specifications =
			specifications
	}

	return products, nil
}

// =====================================
// Get Product By ID
// =====================================

func (s *ProductService) GetProductByID(
	id int64,
) (*models.Product, error) {

	product, err := s.repo.GetProductByID(
		id,
	)

	if err != nil || product == nil {
		return product, err
	}

	// =====================================
	// Load Product Images
	// =====================================

	images, err := s.repo.GetProductImagesByProductID(
		product.ID,
	)

	if err != nil {
		return nil, err
	}

	product.Images = images

	// =====================================
	// Set Thumbnail
	// =====================================

	for _, image := range images {

		if image.IsPrimary {

			product.Thumbnail =
				&image.ImageURL

			break
		}
	}

	// fallback thumbnail
	if product.Thumbnail == nil &&
		len(images) > 0 {

		product.Thumbnail =
			&images[0].ImageURL
	}

	// =====================================
	// Load Specifications
	// =====================================

	specifications, err := s.repo.GetProductSpecifications(
		product.ID,
	)

	if err != nil {
		return nil, err
	}

	product.Specifications = specifications

	// log.Printf("%+v", product.Specifications)

	return product, nil
}

// =====================================
// Update Product
// =====================================

// func (s *ProductService) UpdateProduct(
// 	product *models.Product,
// ) error {

// 	product.Slug = generateSlug(
// 		product.Name,
// 	)

// 	return s.repo.UpdateProduct(
// 		product,
// 	)
// }

func (s *ProductService) UpdateProduct(
	product *models.Product,
) error {

	return s.repo.UpdateProduct(
		product,
	)
}

func (s *ProductService) GetProductSpecsMap(
	productID int64,
) (map[string]string, error) {

	return s.repo.GetProductSpecsMap(
		productID,
	)
}

// =====================================
// Delete Product
// =====================================

func (s *ProductService) DeleteProduct(
	id int64,
) error {

	return s.repo.DeleteProduct(
		id,
	)
}

func (s *ProductService) ResetProductSpecifications(
	productID int64,
) error {

	return s.repo.DeleteProductSpecificationsByProductID(
		productID,
	)
}

// =====================================
// Delete Product Image
// =====================================

func (s *ProductService) DeleteProductImage(
	id int64,
) error {

	img, err := s.repo.GetProductImageByID(id)
	if err == nil && img != nil && s.s3Service != nil {
		_ = s.s3Service.DeleteFileByURL(img.ImageURL)
	}

	return s.repo.DeleteProductImage(
		id,
	)
}

// =====================================
// Count Products
// =====================================

func (s *ProductService) CountProducts() (
	int,
	error,
) {

	return s.repo.CountProducts()
}

func (s *ProductService) CountProductsByType(
	productType string,
) (int, error) {

	return s.repo.CountProductsByType(productType)
}

func (s *ProductService) GetByID(
	ctx context.Context,
	id string,
) (*models.Product, error) {

	return s.repo.FindByID(
		ctx,
		id,
	)
}

// =====================================
// Generate Slug
// =====================================

func generateSlug(
	name string,
) string {

	slug := strings.ToLower(name)

	slug = strings.TrimSpace(slug)

	slug = strings.ReplaceAll(
		slug,
		" ",
		"-",
	)

	reg := regexp.MustCompile(
		`[^a-z0-9\-]`,
	)

	slug = reg.ReplaceAllString(
		slug,
		"",
	)

	reg2 := regexp.MustCompile(
		`-+`,
	)

	slug = reg2.ReplaceAllString(
		slug,
		"-",
	)

	slug = strings.Trim(
		slug,
		"-",
	)

	return slug
}

// func (s *ProductService) GetProductsByType(
// 	productType string,
// ) ([]models.Product, error) {

// 	return s.repo.GetProductsByType(
// 		productType,
// 	)
// }

func (s *ProductService) GetProductsByType(
	productType string,
) ([]models.Product, error) {

	products, err := s.repo.GetProductsByType(
		productType,
	)

	if err != nil {
		return nil, err
	}

	for i := range products {

		images, err := s.repo.GetProductImagesByProductID(
			products[i].ID,
		)

		if err != nil {
			return nil, err
		}

		products[i].Images = images

		if products[i].Thumbnail == nil && len(images) > 0 {
			products[i].Thumbnail = &images[0].ImageURL
		}

		specifications, err := s.repo.GetProductSpecificationsByProductID(
			products[i].ID,
		)

		if err != nil {
			return nil, err
		}

		products[i].Specifications = specifications
	}

	return products, nil
}

func (s *ProductService) GetProductsByTypes(
	types []string,
) ([]models.Product, error) {

	products, err := s.repo.GetProductsByTypes(
		types,
	)

	if err != nil {
		return nil, err
	}

	for i := range products {

		images, err := s.repo.GetProductImagesByProductID(
			products[i].ID,
		)

		if err != nil {
			return nil, err
		}

		products[i].Images = images

		if products[i].Thumbnail == nil && len(images) > 0 {
			products[i].Thumbnail = &images[0].ImageURL
		}

		specifications, err := s.repo.GetProductSpecificationsByProductID(
			products[i].ID,
		)

		if err != nil {
			return nil, err
		}

		products[i].Specifications = specifications
	}

	return products, nil
}

func (s *ProductService) GetIFPSizes() (
	[]string,
	error,
) {

	return s.repo.GetDistinctSizesByType(
		"IFP",
	)
}

func (s *ProductService) GetIFPFilters() (
	*models.IFPFiltersResponse,
	error,
) {

	sizes, err := s.repo.GetDistinctSpecValues(
		"Size",
	)

	if err != nil {
		return nil, err
	}

	processors, err := s.repo.GetDistinctSpecValues(
		"Processor",
	)

	if err != nil {
		return nil, err
	}

	processorSpeeds, err := s.repo.GetDistinctSpecValues(
		"Processor Speed",
	)

	// storages, err := s.repo.GetDistinctStorages()

	if err != nil {
		return nil, err
	}

	response := &models.IFPFiltersResponse{
		Sizes:           sizes,
		Processors:      processors,
		ProcessorSpeeds: processorSpeeds,
		// Storages:        storages,
		SmartFeatures: []string{
			"EDLA",
			"NFC",
		},
	}

	return response, nil
}
