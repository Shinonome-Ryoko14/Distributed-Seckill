package service

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/Shinonome-Ryoko14/Distributed-Seckill/internal/errs"
	"github.com/Shinonome-Ryoko14/Distributed-Seckill/services/order/internal/model"
	"github.com/Shinonome-Ryoko14/Distributed-Seckill/services/order/internal/repository"
)

type fakeOrderRepo struct {
	createErr   error
	getResult   *model.Order
	getErr      error
	createCalls int
	lastNow     time.Time
	lastOrder   *model.Order
	fillPrice   uint32
	fillID      uint64
}

var _ repository.OrderRepository = (*fakeOrderRepo)(nil)

func (f *fakeOrderRepo) CreateWithStock(_ context.Context, o *model.Order, now time.Time) error {
	f.createCalls++
	f.lastNow = now
	f.lastOrder = o
	if f.createErr != nil {
		return f.createErr
	}
	o.Price = f.fillPrice
	o.ID = f.fillID
	return nil
}

func (f *fakeOrderRepo) GetByOrderNo(_ context.Context, _ string) (*model.Order, error) {
	return f.getResult, f.getErr
}

var serviceFixedNow = time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)

func newTestOrderService(repo *fakeOrderRepo) *OrderService {
	return NewOrderService(repo, func() time.Time { return serviceFixedNow })
}

func TestOrderCreateSuccess(t *testing.T) {
	repo := &fakeOrderRepo{fillPrice: 1999, fillID: 42}
	svc := newTestOrderService(repo)

	order, err := svc.Create(context.Background(), CreateOrderInput{UserID: 7, ActivityID: 9})
	if err != nil {
		t.Fatalf("Create() error = %v, want nil", err)
	}
	if order == nil {
		t.Fatal("Create() order = nil")
	}
	if len(order.OrderNo) != 26 {
		t.Errorf("OrderNo length = %d, want 26", len(order.OrderNo))
	}
	if _, err := ulid.Parse(order.OrderNo); err != nil {
		t.Errorf("OrderNo %q is not a valid ULID: %v", order.OrderNo, err)
	}
	if order.Status != model.OrderStatusPending {
		t.Errorf("Status = %d, want %d", order.Status, model.OrderStatusPending)
	}
	if order.Price != 1999 || order.ID != 42 {
		t.Errorf("Price/ID = %d/%d, want 1999/42", order.Price, order.ID)
	}
	if order.UserID != 7 || order.ActivityID != 9 {
		t.Errorf("UserID/ActivityID = %d/%d, want 7/9", order.UserID, order.ActivityID)
	}
	if repo.createCalls != 1 {
		t.Errorf("repo.CreateWithStock calls = %d, want 1", repo.createCalls)
	}
	if !repo.lastNow.Equal(serviceFixedNow) {
		t.Errorf("repo now = %v, want %v", repo.lastNow, serviceFixedNow)
	}
	if repo.lastOrder != order {
		t.Error("repo received a different order pointer")
	}
}

func TestOrderCreateInvalidParam(t *testing.T) {
	cases := []struct {
		name string
		in   CreateOrderInput
	}{
		{"zero user id", CreateOrderInput{UserID: 0, ActivityID: 9}},
		{"zero activity id", CreateOrderInput{UserID: 7, ActivityID: 0}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeOrderRepo{}
			svc := newTestOrderService(repo)

			_, err := svc.Create(context.Background(), tc.in)
			appErr := requireAppError(t, err)
			if appErr.Code != errs.CodeOrderInvalid || appErr.HTTPStatus != http.StatusBadRequest {
				t.Errorf("code/status = %d/%d, want %d/%d",
					appErr.Code, appErr.HTTPStatus, errs.CodeOrderInvalid, http.StatusBadRequest)
			}
			if repo.createCalls != 0 {
				t.Errorf("repo.CreateWithStock calls = %d, want 0", repo.createCalls)
			}
		})
	}
}

func TestOrderCreateRepoErrorMapping(t *testing.T) {
	cases := []struct {
		name       string
		repoErr    error
		wantCode   errs.Code
		wantStatus int
	}{
		{"activity not open", repository.ErrActivityNotOpen, errs.CodeOrderActivityNotOpen, http.StatusConflict},
		{"sold out", repository.ErrSoldOut, errs.CodeSoldOut, http.StatusConflict},
		{"already bought", repository.ErrAlreadyBought, errs.CodeAlreadyBought, http.StatusConflict},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeOrderRepo{createErr: tc.repoErr}
			svc := newTestOrderService(repo)

			_, err := svc.Create(context.Background(), CreateOrderInput{UserID: 7, ActivityID: 9})
			appErr := requireAppError(t, err)
			if appErr.Code != tc.wantCode || appErr.HTTPStatus != tc.wantStatus {
				t.Errorf("code/status = %d/%d, want %d/%d",
					appErr.Code, appErr.HTTPStatus, tc.wantCode, tc.wantStatus)
			}
			if !errors.Is(err, tc.repoErr) {
				t.Errorf("Create() error = %v, want it to wrap %v", err, tc.repoErr)
			}
		})
	}
}

func TestOrderCreateUnknownRepoError(t *testing.T) {
	base := errors.New("db down")
	repo := &fakeOrderRepo{createErr: base}
	svc := newTestOrderService(repo)

	_, err := svc.Create(context.Background(), CreateOrderInput{UserID: 7, ActivityID: 9})
	if !errors.Is(err, base) {
		t.Fatalf("Create() error = %v, want it to wrap %v", err, base)
	}

	appErr := errs.From(err)
	if appErr.Code != errs.CodeInternal || appErr.HTTPStatus != http.StatusInternalServerError {
		t.Errorf("From(err) code/status = %d/%d, want %d/%d",
			appErr.Code, appErr.HTTPStatus, errs.CodeInternal, http.StatusInternalServerError)
	}
	if appErr.Code >= 10000 && appErr.Code < 30000 {
		t.Errorf("From(err) code = %d, want no user/product domain code", appErr.Code)
	}
}

func TestOrderGetByOrderNoForward(t *testing.T) {
	want := &model.Order{OrderNo: "01J00000000000000000000000"}
	repo := &fakeOrderRepo{getResult: want}
	svc := newTestOrderService(repo)

	got, err := svc.GetByOrderNo(context.Background(), want.OrderNo)
	if err != nil {
		t.Fatalf("GetByOrderNo() error = %v, want nil", err)
	}
	if got != want {
		t.Errorf("GetByOrderNo() = %p, want %p", got, want)
	}
}

func requireAppError(t *testing.T, err error) *errs.AppError {
	t.Helper()
	if err == nil {
		t.Fatal("error = nil, want *errs.AppError")
	}
	var appErr *errs.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("error = %T %v, want *errs.AppError", err, err)
	}
	return appErr
}
