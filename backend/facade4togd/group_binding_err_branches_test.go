package facade4togd

// group_binding_err_branches_test.go — error-injection tests for BindGroup,
// UnbindGroup, and ListSpotGroupBindings transaction error paths.

import (
	"context"
	"errors"
	"testing"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/dalgo/mocks/mock_dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/togethered/backend/models4togd"
	"go.uber.org/mock/gomock"
)

// ---- BindGroup: transaction error paths ----

func TestBindGroup_LoadReverseError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New("load reverse error"))

	f := newMockTxFacade(t, mockTx)
	if err := f.BindGroup(context.Background(), "u1", "s1", "telegram", "g1", false); err == nil {
		t.Error("expected error from reverse binding Get, got nil")
	}
}

func TestBindGroup_DeleteOldForwardError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	// The reverse record exists, pointing to old-spot. BindGroup loads the
	// target forward record before attempting its first write.
	getCount := 0
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			getCount++
			if getCount == 1 {
				markFound(r)
				dbo := r.Data().(*models4togd.GroupChatBindingDbo)
				dbo.SpotID = "old-spot"
				dbo.Platform = "telegram"
				dbo.GroupChatID = "g1"
				return nil
			}
			markNotFound(r)
			return record.ErrRecordNotFound
		}).Times(2)
	// Delete of old forward binding returns a non-not-found error.
	mockTx.EXPECT().Delete(gomock.Any(), gomock.Any()).Return(errors.New("delete old forward error"))

	f := newMockTxFacade(t, mockTx)
	if err := f.BindGroup(context.Background(), "u1", "s1", "telegram", "g1", false); err == nil {
		t.Error("expected error from deleting old forward binding, got nil")
	}
}

func TestBindGroup_LoadForwardError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	seq := 0
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			seq++
			if seq == 1 {
				// Reverse record: not found (fresh bind)
				markNotFound(r)
				return record.ErrRecordNotFound
			}
			// Forward record Get: returns a non-not-found error
			return errors.New("load forward error")
		}).Times(2)

	f := newMockTxFacade(t, mockTx)
	if err := f.BindGroup(context.Background(), "u1", "s1", "telegram", "g1", false); err == nil {
		t.Error("expected error from forward binding Get, got nil")
	}
}

func TestBindGroup_InsertForwardError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			markNotFound(r)
			return record.ErrRecordNotFound
		}).Times(2)
	mockTx.EXPECT().Insert(gomock.Any(), gomock.Any()).Return(errors.New("insert forward error"))

	f := newMockTxFacade(t, mockTx)
	if err := f.BindGroup(context.Background(), "u1", "s1", "telegram", "g1", false); err == nil {
		t.Error("expected error from Insert(forward), got nil")
	}
}

func TestBindGroup_UpdateForwardError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	seq := 0
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			seq++
			if seq == 1 {
				// Reverse record: not found
				markNotFound(r)
				return record.ErrRecordNotFound
			}
			// Forward record: exists with Muted=false (default)
			markFound(r)
			if dbo, ok := r.Data().(*models4togd.GroupBindingDbo); ok {
				dbo.Platform = "telegram"
				dbo.GroupChatID = "g1"
				dbo.SpotID = "s1"
				dbo.Muted = false
			}
			return nil
		}).Times(2)
	// Update of forward muted=true fails.
	mockTx.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("update forward error"))

	f := newMockTxFacade(t, mockTx)
	// Pass muted=true to trigger the muted-change update path.
	if err := f.BindGroup(context.Background(), "u1", "s1", "telegram", "g1", true); err == nil {
		t.Error("expected error from Update(forward muted), got nil")
	}
}

func TestBindGroup_InsertReverseError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			markNotFound(r)
			return record.ErrRecordNotFound
		}).Times(2)
	insertSeq := 0
	mockTx.EXPECT().Insert(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ record.Record, _ ...dal.InsertOption) error {
			insertSeq++
			if insertSeq == 1 {
				return nil // forward insert succeeds
			}
			return errors.New("insert reverse error")
		}).Times(2)

	f := newMockTxFacade(t, mockTx)
	if err := f.BindGroup(context.Background(), "u1", "s1", "telegram", "g1", false); err == nil {
		t.Error("expected error from Insert(reverse), got nil")
	}
}

func TestBindGroup_UpdateReverseError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	seq := 0
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			seq++
			if seq == 1 {
				// Reverse record: exists but pointing to "old-spot" (different from "s1")
				markFound(r)
				if dbo, ok := r.Data().(*models4togd.GroupChatBindingDbo); ok {
					dbo.SpotID = "old-spot"
					dbo.Platform = "telegram"
					dbo.GroupChatID = "g1"
				}
				return nil
			}
			// Forward record: not found (new binding to s1)
			markNotFound(r)
			return record.ErrRecordNotFound
		}).Times(2)
	// Delete of old-spot forward binding: not-found (defensive, acceptable).
	mockTx.EXPECT().Delete(gomock.Any(), gomock.Any()).Return(record.ErrRecordNotFound)
	// Insert of new forward succeeds.
	mockTx.EXPECT().Insert(gomock.Any(), gomock.Any()).Return(nil)
	// Update of reverse (spotID changes from old-spot to s1) fails.
	mockTx.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("update reverse error"))

	f := newMockTxFacade(t, mockTx)
	if err := f.BindGroup(context.Background(), "u1", "s1", "telegram", "g1", false); err == nil {
		t.Error("expected error from Update(reverse), got nil")
	}
}

// ---- UnbindGroup: transaction error paths ----

func TestUnbindGroup_ForwardDeleteError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().Delete(gomock.Any(), gomock.Any()).Return(errors.New("forward delete error"))

	f := newMockTxFacade(t, mockTx)
	if err := f.UnbindGroup(context.Background(), "s1", "telegram", "g1"); err == nil {
		t.Error("expected error from forward Delete, got nil")
	}
}

func TestUnbindGroup_ReverseDeleteError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	deleteSeq := 0
	mockTx.EXPECT().Delete(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ *record.Key) error {
			deleteSeq++
			if deleteSeq == 1 {
				return nil // forward delete succeeds
			}
			return errors.New("reverse delete error")
		}).Times(2)

	f := newMockTxFacade(t, mockTx)
	if err := f.UnbindGroup(context.Background(), "s1", "telegram", "g1"); err == nil {
		t.Error("expected error from reverse Delete, got nil")
	}
}

// ---- ListSpotGroupBindings: query error ----

// listBindingsErrDB wraps a dal.DB and makes ExecuteQueryAndReadAllToRecords fail
// by returning an error from ExecuteQueryToRecordsReader.
type listBindingsErrDB struct {
	dal.DB
	err error
}

func (d listBindingsErrDB) ExecuteQueryToRecordsReader(_ context.Context, _ dal.Query) (dal.RecordsReader, error) {
	return nil, d.err
}

func TestListSpotGroupBindings_QueryError(t *testing.T) {
	f := newTestFacade(listBindingsErrDB{DB: newMemFacade().db, err: errors.New("query error")})
	_, err := f.ListSpotGroupBindings(context.Background(), "s1")
	if err == nil {
		t.Fatal("expected error from query failure, got nil")
	}
}
