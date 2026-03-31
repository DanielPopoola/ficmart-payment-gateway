package handlers

import (
	"context"
	"net/http"

	"github.com/DanielPopoola/ficmart-payment-gateway/internal/api"
)

// GetPaymentByID handles GET /payments/{paymentID}.
func (h *Handlers) GetPaymentByID(
	ctx context.Context,
	request api.GetPaymentByIDRequestObject,
) (api.GetPaymentByIDResponseObject, error) {

	paymentID := request.PaymentID.String()

	payment, err := h.paymentRepo.FindByID(ctx, paymentID)
	if err != nil {
		return mapIdErrorToAPIResponse(err)
	}

	apiPayment, err := ToAPIPayment(payment)
	if err != nil {
		return mapIdErrorToAPIResponse(err)
	}

	return api.GetPaymentByID200JSONResponse{
		Success: true,
		Data:    apiPayment,
	}, nil

}

// GetPaymentsByCustomer handles GET /payments/customer/{customerID}.
func (h *Handlers) GetPaymentsByCustomer(
	ctx context.Context,
	request api.GetPaymentsByCustomerRequestObject,
) (api.GetPaymentsByCustomerResponseObject, error) {

	customerID := request.CustomerID
	limit := request.Params.Limit
	offset := request.Params.Offset

	customerPayment, err := h.paymentRepo.FindByCustomerID(ctx, customerID, limit, offset)
	if err != nil {
		return mapCustomerErrorToAPIResponse(err)
	}

	apiPayment, err := ToAPIPayments(customerPayment)
	if err != nil {
		return mapCustomerErrorToAPIResponse(err)
	}

	return api.GetPaymentsByCustomer200JSONResponse{
		Success: true,
		Data:    apiPayment,
	}, nil
}

// GetPaymentByOrder handles GET /payments/order/{orderID}.
func (h *Handlers) GetPaymentByOrder(
	ctx context.Context,
	request api.GetPaymentByOrderRequestObject,
) (api.GetPaymentByOrderResponseObject, error) {

	orderID := request.OrderID

	payment, err := h.paymentRepo.FindByOrderID(ctx, orderID)
	if err != nil {
		return mapOrderErrorToAPIResponse(err)
	}

	apiPayment, err := ToAPIPayment(payment)
	if err != nil {
		return mapOrderErrorToAPIResponse(err)
	}

	return api.GetPaymentByOrder200JSONResponse{
		Success: true,
		Data:    apiPayment,
	}, nil
}

func mapIdErrorToAPIResponse(err error) (api.GetPaymentByIDResponseObject, error) {
	statusCode, errorResponse := BuildErrorResponse(err)

	switch statusCode {
	case http.StatusNotFound:
		return api.GetPaymentByID404JSONResponse(errorResponse), nil
	case http.StatusInternalServerError:
		return api.GetPaymentByID500JSONResponse(errorResponse), nil
	default:
		return api.GetPaymentByID500JSONResponse(errorResponse), nil
	}
}

func mapOrderErrorToAPIResponse(err error) (api.GetPaymentByOrderResponseObject, error) {
	statusCode, errorResponse := BuildErrorResponse(err)

	switch statusCode {
	case http.StatusNotFound:
		return api.GetPaymentByOrder404JSONResponse(errorResponse), nil
	case http.StatusInternalServerError:
		return api.GetPaymentByOrder500JSONResponse(errorResponse), nil
	default:
		return api.GetPaymentByOrder500JSONResponse(errorResponse), nil
	}
}

func mapCustomerErrorToAPIResponse(err error) (api.GetPaymentsByCustomerResponseObject, error) {
	statusCode, errorResponse := BuildErrorResponse(err)

	switch statusCode {
	case http.StatusNotFound:
		return api.GetPaymentsByCustomer404JSONResponse(errorResponse), nil
	case http.StatusInternalServerError:
		return api.GetPaymentsByCustomer500JSONResponse(errorResponse), nil
	default:
		return api.GetPaymentsByCustomer500JSONResponse(errorResponse), nil
	}
}
