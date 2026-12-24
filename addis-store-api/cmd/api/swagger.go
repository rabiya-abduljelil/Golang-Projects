package main

import (
	"net/http"
)

const openAPISpec = `{
  "openapi": "3.0.3",
  "info": {
    "title": "Addis Store Back-Office & POS API",
    "version": "1.0.0",
    "description": "Retail POS and batch-level inventory API for Addis Store (Bole Road, Addis Ababa). All currency values are integer santim (1 ETB = 100 santim)."
  },
  "servers": [{ "url": "http://localhost:8080" }],
  "components": {
    "securitySchemes": {
      "bearerAuth": {
        "type": "http",
        "scheme": "bearer",
        "bearerFormat": "JWT"
      }
    }
  },
  "security": [{ "bearerAuth": [] }],
  "paths": {
    "/v1/healthcheck": {
      "get": {
        "summary": "Healthcheck (Public)",
        "security": [],
        "responses": { "200": { "description": "Service available" } }
      }
    },
    "/v1/auth/login": {
      "post": {
        "summary": "Login for access + refresh token pair",
        "security": [],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "phone": { "type": "string", "example": "+251900000201" },
                  "password": { "type": "string", "example": "owner123" }
                }
              }
            }
          }
        },
        "responses": {
          "200": { "description": "Token pair issued" },
          "401": { "description": "Invalid credentials" }
        }
      }
    },
    "/v1/auth/refresh": {
      "post": {
        "summary": "Rotate refresh token for new token pair",
        "security": [],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "refresh_token": { "type": "string" }
                }
              }
            }
          }
        },
        "responses": {
          "200": { "description": "Rotated token pair" },
          "401": { "description": "Expired or already-used refresh token" }
        }
      }
    },
    "/v1/products": {
      "get": {
        "summary": "List catalog products with search & stock status filters",
        "parameters": [
          { "name": "q", "in": "query", "schema": { "type": "string" } },
          { "name": "category", "in": "query", "schema": { "type": "string" } },
          { "name": "status", "in": "query", "schema": { "type": "string", "enum": ["in_stock", "low", "out"] } }
        ],
        "responses": { "200": { "description": "Filtered product list" } }
      },
      "post": {
        "summary": "Create product (Owner only)",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "id": { "type": "string", "example": "COS-099" },
                  "name": { "type": "string", "example": "Shea butter 300g" },
                  "category": { "type": "string", "example": "Cosmetics" },
                  "buying_santim": { "type": "integer", "example": 25000 },
                  "selling_santim": { "type": "integer", "example": 39000 },
                  "reorder_level": { "type": "integer", "example": 5 }
                }
              }
            }
          }
        },
        "responses": { "201": { "description": "Product created" }, "403": { "description": "Owner only" } }
      }
    },
    "/v1/products/{id}": {
      "get": {
        "summary": "Get product details",
        "parameters": [{ "name": "id", "in": "path", "required": true, "schema": { "type": "string", "example": "COS-007" } }],
        "responses": { "200": { "description": "Product detail" }, "404": { "description": "Not found" } }
      },
      "patch": {
        "summary": "Update product or selling price (Owner only, logs price change)",
        "parameters": [{ "name": "id", "in": "path", "required": true, "schema": { "type": "string", "example": "FUR-004" } }],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": { "selling_santim": { "type": "integer", "example": 950000 } }
              }
            }
          }
        },
        "responses": { "200": { "description": "Product updated" } }
      }
    },
    "/v1/products/{id}/image": {
      "post": {
        "summary": "Upload product image (Owner only, max 2MB JPEG/PNG/WebP)",
        "parameters": [{ "name": "id", "in": "path", "required": true, "schema": { "type": "string", "example": "COS-007" } }],
        "requestBody": {
          "content": {
            "multipart/form-data": {
              "schema": {
                "type": "object",
                "properties": { "image": { "type": "string", "format": "binary" } }
              }
            }
          }
        },
        "responses": { "200": { "description": "Image uploaded" }, "422": { "description": "Invalid file type or size" } }
      },
      "get": {
        "summary": "Download product image",
        "parameters": [{ "name": "id", "in": "path", "required": true, "schema": { "type": "string", "example": "COS-007" } }],
        "responses": { "200": { "description": "Image binary" }, "404": { "description": "No image" } }
      }
    },
    "/v1/deliveries": {
      "post": {
        "summary": "Receive supplier stock delivery / GRN (Stock Keeper or Owner)",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "product_id": { "type": "string", "example": "COS-007" },
                  "supplier": { "type": "string", "example": "Merkato Cosmetics Wholesale" },
                  "quantity": { "type": "integer", "example": 10 },
                  "batch_number": { "type": "string", "example": "B24-007B" },
                  "expiry_date": { "type": "string", "example": "2028-06-01" }
                }
              }
            }
          }
        },
        "responses": { "201": { "description": "Delivery recorded" }, "422": { "description": "Validation failed" } }
      }
    },
    "/v1/adjustments": {
      "post": {
        "summary": "Log stock adjustment (Stock Keeper or Owner)",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "product_id": { "type": "string", "example": "COS-007" },
                  "delta": { "type": "integer", "example": -1 },
                  "reason": { "type": "string", "enum": ["damaged", "expired", "counted_difference", "customer_return"] }
                }
              }
            }
          }
        },
        "responses": { "201": { "description": "Adjustment logged" }, "422": { "description": "Negative stock or invalid reason" } }
      }
    },
    "/v1/sales": {
      "post": {
        "summary": "Create POS sale with 15% VAT & stock deduction (Cashier or Owner)",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "payment_method": { "type": "string", "enum": ["cash", "mobile_money", "credit"], "example": "mobile_money" },
                  "discount_santim": { "type": "integer", "example": 0 },
                  "items": {
                    "type": "array",
                    "items": {
                      "type": "object",
                      "properties": {
                        "product_id": { "type": "string", "example": "COS-018" },
                        "quantity": { "type": "integer", "example": 2 }
                      }
                    }
                  }
                }
              }
            }
          }
        },
        "responses": { "201": { "description": "Sale created" }, "422": { "description": "Insufficient stock or validation failed" } }
      },
      "get": {
        "summary": "List sales (Cashier sees own sales; Owner sees all)",
        "responses": { "200": { "description": "Scoped sales list" } }
      }
    },
    "/v1/sales/{id}": {
      "get": {
        "summary": "Get single sale (404 if another cashier's sale)",
        "parameters": [{ "name": "id", "in": "path", "required": true, "schema": { "type": "string", "example": "S-001067" } }],
        "responses": { "200": { "description": "Sale receipt" }, "404": { "description": "Not found or not yours" } }
      },
      "patch": {
        "summary": "Void a completed sale (restores stock; 422 if already voided)",
        "parameters": [{ "name": "id", "in": "path", "required": true, "schema": { "type": "string", "example": "S-001067" } }],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "status": { "type": "string", "example": "voided" },
                  "reason": { "type": "string", "example": "customer changed mind" }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Sale voided" }, "404": { "description": "Not found or not yours" }, "422": { "description": "Illegal state transition" } }
      }
    },
    "/v1/reports/summary": {
      "get": {
        "summary": "Owner daily/overall financial & low-stock report",
        "responses": { "200": { "description": "Summary report" }, "403": { "description": "Owner only" } }
      }
    },
	"/v1/activity-logs": {
"get": {
"summary": "Owner audit log (price changes, stock movements, voided sales)",
"responses": { "200": { "description": "Audit logs" }, "403": { "description": "Owner only" } }
}
},
"/v1/stream": {
"get": {
"summary": "Live Server-Sent Events (SSE) stream for real-time sales & low-stock alerts",
"responses": { "200": { "description": "text/event-stream" } }
}
}
}
}`
const swaggerHTML = `



Addis Store API — Swagger UI
window.onload = () => {
SwaggerUIBundle({
url: '/openapi.json',
dom_id: '#swagger-ui',
presets: [SwaggerUIBundle.presets.apis, SwaggerUIBundle.SwaggerUIStandalonePreset],
layout: 'BaseLayout'
});
};


`

func (app *application) handleOpenAPISpec(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(openAPISpec))
}
func (app *application) handleSwaggerUI(w http.ResponseWriter, r *http.Request) {
	// Relax CSP on Swagger page only so unpkg Swagger UI scripts load cleanly
	w.Header().Set("Content-Security-Policy", "default-src 'self' https://unpkg.com 'unsafe-inline'; img-src 'self' data: https://unpkg.com")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(swaggerHTML))
}
