package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Shinonome-Ryoko14/Distributed-Seckill/internal/errs"
	"github.com/Shinonome-Ryoko14/Distributed-Seckill/services/order/internal/model"
	"github.com/Shinonome-Ryoko14/Distributed-Seckill/services/order/internal/service"
)

type fakeOrderService struct {
	createResult *model.Order
	createErr    error
	createCalls  int
	lastInput    service.CreateOrderInput
}

var _ orderService = (*fakeOrderService)(nil)

func (f *fakeOrderService) Create(_ context.Context, in service.CreateOrderInput) (*model.Order, error) {
	f.createCalls++
	f.lastInput = in
	return f.createResult, f.createErr
}

func newTestOrderRouter(fake *fakeOrderService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	return NewRouter(NewOrderHandler(fake))
}

type orderResponse struct {
	Code    errs.Code       `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func doOrderRequest(t *testing.T, r *gin.Engine, method, path, body string) (int, orderResponse) {
	t.Helper()

	req := httptest.NewRequestWithContext(context.Background(), method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var resp orderResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v (body=%s)", err, w.Body.String())
	}
	return w.Code, resp
}

func TestCreateInternalSuccess(t *testing.T) {
	const orderNo = "01J000000000000000000000"
	fake := &fakeOrderService{createResult: &model.Order{
		ID:         42,
		OrderNo:    orderNo,
		UserID:     7,
		ActivityID: 9,
		Price:      1999,
		Status:     model.OrderStatusPending,
	}}
	r := newTestOrderRouter(fake)

	status, resp := doOrderRequest(t, r, http.MethodPost, "/internal/orders", `{"user_id":7,"activity_id":9}`)
	if status != http.StatusOK || resp.Code != errs.CodeOK {
		t.Fatalf("status=%d code=%d, want 200/0", status, resp.Code)
	}

	var data struct {
		OrderNo string `json:"order_no"`
		Price   uint32 `json:"price"`
	}
	if err := json.Unmarshal(resp.Data, &data); err != nil {
		t.Fatalf("unmarshal data: %v", err)
	}
	if data.OrderNo != orderNo || data.Price != 1999 {
		t.Errorf("data.order_no/price = %q/%d, want %q/1999", data.OrderNo, data.Price, orderNo)
	}
	if fake.createCalls != 1 {
		t.Errorf("svc.Create calls = %d, want 1", fake.createCalls)
	}
	if fake.lastInput.UserID != 7 || fake.lastInput.ActivityID != 9 {
		t.Errorf("svc.Create input = %+v, want user 7 activity 9", fake.lastInput)
	}
}

func TestCreateInternalInvalidJSON(t *testing.T) {
	fake := &fakeOrderService{}
	r := newTestOrderRouter(fake)

	status, resp := doOrderRequest(t, r, http.MethodPost, "/internal/orders", `{`)
	if status != http.StatusBadRequest || resp.Code != errs.CodeOrderInvalid {
		t.Fatalf("status=%d code=%d, want 400/%d", status, resp.Code, errs.CodeOrderInvalid)
	}
	if fake.createCalls != 0 {
		t.Errorf("svc.Create called %d times, want 0", fake.createCalls)
	}
}

func TestCreateInternalBusinessErrors(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want errs.Code
	}{
		{"sold out", errs.New(errs.CodeSoldOut, "sold out", http.StatusConflict), errs.CodeSoldOut},
		{"already bought", errs.New(errs.CodeAlreadyBought, "already bought", http.StatusConflict), errs.CodeAlreadyBought},
		{"activity not open", errs.New(errs.CodeOrderActivityNotOpen, "activity not open", http.StatusConflict), errs.CodeOrderActivityNotOpen},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newTestOrderRouter(&fakeOrderService{createErr: tc.err})

			status, resp := doOrderRequest(t, r, http.MethodPost, "/internal/orders", `{"user_id":7,"activity_id":9}`)
			if status != http.StatusConflict || resp.Code != tc.want {
				t.Fatalf("status=%d code=%d, want %d/%d", status, resp.Code, http.StatusConflict, tc.want)
			}
		})
	}
}
