package facade4budgetus

import (
	"context"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
)

// A storage that fails on demand, so the facade's write-error paths are
// exercised rather than merely written.
//
// This is a double for the DATABASE, not for the budgetus backend: the facades
// under test are the real ones, running their real logic against a real
// in-memory database, with one call made to fail. Nothing about budgetus is
// simulated. A storage write can fail in production — a contended transaction,
// a lost connection — and a money write whose failure path has never run is a
// write that reports success it did not achieve.
//
// dal.DB is a sealed interface, but it is explicitly designed to be decorated:
// embedding it promotes the unexported marker method along with everything the
// decorator does not override.

type failingWriteDB struct {
	dal.DB
	failSet      error
	failSetMulti error
	failDelete   error
	failGet      func(record.Record) error
	failGetMulti error
	// failGetMultiIf, when set, decides per-call whether a GetMulti batch
	// fails, by inspecting the records it was asked to load. This lets a test
	// fail one GetMulti caller (e.g. an allocation-reference lookup) without
	// also tripping an earlier, unrelated GetMulti the shared space-worker
	// machinery issues first (loading the Space and module documents).
	failGetMultiIf func([]record.Record) error
}

func (db failingWriteDB) RunReadwriteTransaction(ctx context.Context, f dal.RWTxWorker, options ...dal.TransactionOption) error {
	return db.DB.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return f(ctx, failingWriteTx{ReadwriteTransaction: tx, failSet: db.failSet, failSetMulti: db.failSetMulti, failDelete: db.failDelete, failGet: db.failGet, failGetMulti: db.failGetMulti, failGetMultiIf: db.failGetMultiIf})
	}, options...)
}

type failingWriteTx struct {
	dal.ReadwriteTransaction
	failSet        error
	failSetMulti   error
	failDelete     error
	failGet        func(record.Record) error
	failGetMulti   error
	failGetMultiIf func([]record.Record) error
}

func (tx failingWriteTx) Get(ctx context.Context, r record.Record) error {
	if tx.failGet != nil {
		if err := tx.failGet(r); err != nil {
			return err
		}
	}
	return tx.ReadwriteTransaction.Get(ctx, r)
}

func (tx failingWriteTx) GetMulti(ctx context.Context, records []record.Record) error {
	if tx.failGetMulti != nil {
		return tx.failGetMulti
	}
	if tx.failGetMultiIf != nil {
		if err := tx.failGetMultiIf(records); err != nil {
			return err
		}
	}
	return tx.ReadwriteTransaction.GetMulti(ctx, records)
}

func (tx failingWriteTx) SetMulti(ctx context.Context, records []record.Record) error {
	if tx.failSetMulti != nil {
		return tx.failSetMulti
	}
	return tx.ReadwriteTransaction.SetMulti(ctx, records)
}

func (tx failingWriteTx) Set(ctx context.Context, r record.Record) error {
	if tx.failSet != nil {
		return tx.failSet
	}
	return tx.ReadwriteTransaction.Set(ctx, r)
}

func (tx failingWriteTx) Delete(ctx context.Context, key *record.Key) error {
	if tx.failDelete != nil {
		return tx.failDelete
	}
	return tx.ReadwriteTransaction.Delete(ctx, key)
}
