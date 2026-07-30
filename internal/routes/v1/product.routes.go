package v1

import (
	"net/http"

	"qonevo-backend/internal/controllers"
	"qonevo-backend/internal/middleware"
)

func ProductRoutes(
	mux *http.ServeMux,
	product *controllers.ProductController,
) {

	// =====================================
	// Products Listing
	// =====================================

	mux.Handle(
		"/products",
		middleware.RequireAuth(
			http.HandlerFunc(func(
				w http.ResponseWriter,
				r *http.Request,
			) {

				switch r.Method {

				case http.MethodGet:
					product.Index(w, r)

				case http.MethodPost:
					product.Store(w, r)

				default:

					http.Error(
						w,
						"method not allowed",
						http.StatusMethodNotAllowed,
					)
				}
			}),
		),
	)

	// =====================================
	// Create Product Page
	// =====================================

	mux.Handle(
		"/products/create",
		middleware.RequireAuth(
			http.HandlerFunc(
				product.CreatePage,
			),
		),
	)

	mux.Handle(
		"/cameras/create",
		middleware.RequireAuth(
			http.HandlerFunc(
				product.CreateCameraPage,
			),
		),
	)

	mux.Handle(
		"/camera/edit/",
		middleware.RequireAuth(
			http.HandlerFunc(
				product.EditCameraPage,
			),
		),
	)

	mux.Handle(
		"/cameras",
		middleware.RequireAuth(
			http.HandlerFunc(
				product.CameraIndex,
			),
		),
	)

	// =====================================
	// Outdoor LED Routes
	// =====================================

	mux.Handle(
		"/outdoor-leds",
		middleware.RequireAuth(
			http.HandlerFunc(
				product.OutdoorLEDIndex,
			),
		),
	)

	mux.Handle(
		"/outdoor-leds/create",
		middleware.RequireAuth(
			http.HandlerFunc(
				product.CreateOutdoorLEDPage,
			),
		),
	)

	mux.Handle(
		"/outdoor-leds/edit/",
		middleware.RequireAuth(
			http.HandlerFunc(
				product.EditOutdoorLEDPage,
			),
		),
	)

	// =====================================
	// Indoor LED Routes
	// =====================================

	mux.Handle(
		"/indoor-leds",
		middleware.RequireAuth(
			http.HandlerFunc(
				product.IndoorLEDIndex,
			),
		),
	)

	mux.Handle(
		"/indoor-leds/create",
		middleware.RequireAuth(
			http.HandlerFunc(
				product.CreateIndoorLEDPage,
			),
		),
	)

	mux.Handle(
		"/indoor-leds/edit/",
		middleware.RequireAuth(
			http.HandlerFunc(
				product.EditIndoorLEDPage,
			),
		),
	)

	// =====================================
	// Edit Product Page
	// =====================================

	mux.Handle(
		"/products/edit/",
		middleware.RequireAuth(
			http.HandlerFunc(
				product.EditPage,
			),
		),
	)

	// =====================================
	// Update Product
	// =====================================

	mux.Handle(
		"/products/update/",
		middleware.RequireAuth(
			http.HandlerFunc(
				product.Update,
			),
		),
	)

	// =====================================
	// Delete Product
	// =====================================

	mux.Handle(
		"/products/delete/",
		middleware.RequireAuth(
			http.HandlerFunc(
				product.Delete,
			),
		),
	)
	mux.Handle(
		"/products/image/delete/",
		middleware.RequireAuth(
			http.HandlerFunc(
				product.DeleteImage,
			),
		),
	)
	mux.Handle(
		"/products/images/upload/",
		middleware.RequireAuth(
			http.HandlerFunc(
				product.UploadImages,
			),
		),
	)
}
