package gateway

import (
	"context"
	"encoding/json"
	"net/http"

	pb "github.com/dessinyunyun/banking-microservices/contracts/gen/go/example/v1"
	"github.com/dessinyunyun/go-common/apperror"
	"github.com/dessinyunyun/go-common/httpx"
	appstatus "github.com/dessinyunyun/go-common/status"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

func writeError(w http.ResponseWriter, err error) {
	response := httpx.NewError(err)
	w.Header().Set("Content-Type", "application/json")
	if response.HTTPCode == http.StatusUnauthorized {
		w.Header().Set("WWW-Authenticate", "Bearer")
	}
	w.WriteHeader(response.HTTPCode)
	_ = json.NewEncoder(w).Encode(response)
}

func forwardResponse(_ context.Context, message proto.Message) (any, error) {
	code := http.StatusOK
	switch response := message.(type) {
	case *pb.GetNoteResponse:
		message = response.Note
	case *pb.GetItemResponse:
		message = response.Item
	}
	raw, err := (protojson.MarshalOptions{EmitUnpopulated: true}).Marshal(message)
	if err != nil {
		return nil, err
	}
	return httpx.NewSuccess(code, json.RawMessage(raw)), nil
}

func gatewayError(_ context.Context, _ *runtime.ServeMux, _ runtime.Marshaler, w http.ResponseWriter, _ *http.Request, err error) {
	s := status.Convert(err)
	kind := apperror.KindInternal
	message := "internal server error"
	switch s.Code() {
	case codes.InvalidArgument:
		kind = apperror.KindInvalidInput
		message = s.Message()
	case codes.Unauthenticated:
		kind = apperror.KindUnauthenticated
		message = "authentication required"
	case codes.PermissionDenied:
		kind = apperror.KindPermissionDenied
		message = "permission denied"
	case codes.NotFound:
		kind = apperror.KindNotFound
		message = "resource not found"
	case codes.AlreadyExists:
		kind = apperror.KindConflict
		message = "note already exists"
	case codes.Unavailable:
		kind = apperror.KindUnavailable
		message = "service unavailable"
	case codes.DeadlineExceeded:
		kind = apperror.KindDeadlineExceeded
		message = "request deadline exceeded"
	case codes.Canceled:
		kind = apperror.KindCanceled
		message = "request canceled"
	case codes.ResourceExhausted:
		kind = apperror.KindRateLimited
		message = "request limit exceeded"
	case codes.Unimplemented:
		kind = apperror.KindUnsupportedOperation
		message = "method not allowed"
	}
	writeError(w, appstatus.New(kind, message))
}

func routingError(_ context.Context, _ *runtime.ServeMux, _ runtime.Marshaler, w http.ResponseWriter, _ *http.Request, code int) {
	kind := appstatus.NotFound
	if code == http.StatusMethodNotAllowed {
		kind = appstatus.UnsupportedOperation
	}
	if code == http.StatusBadRequest {
		kind = appstatus.InvalidInput
	}
	writeError(w, appstatus.New(kind, http.StatusText(code)))
}
