package db

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

// Chạy 5 lần chuyển tiền SONG SONG (goroutine) để kiểm tra transaction có đúng không
func TestTransferTx(t *testing.T) {
	store := NewStore(testDB)
	account1 := createRandomAccount(t)
	account2 := createRandomAccount(t)

	n := 5
	amount := int64(10)
	errs := make(chan error)
	results := make(chan TransferTxResult)

	for i := 0; i < n; i++ {
		go func() {
			result, err := store.TransferTx(context.Background(), TransferTxParams{
				FromAccountID: account1.ID,
				ToAccountID:   account2.ID,
				Amount:        amount,
			})
			errs <- err
			results <- result
		}()
	}

	for i := 0; i < n; i++ {
		require.NoError(t, <-errs)
		result := <-results
		require.Equal(t, account1.ID, result.Transfer.FromAccountID)
		require.Equal(t, -amount, result.FromEntry.Amount)
		require.Equal(t, amount, result.ToEntry.Amount)
	}

	updated1, err := store.GetAccount(context.Background(), account1.ID)
	require.NoError(t, err)
	updated2, err := store.GetAccount(context.Background(), account2.ID)
	require.NoError(t, err)

	require.Equal(t, account1.Balance-int64(n)*amount, updated1.Balance)
	require.Equal(t, account2.Balance+int64(n)*amount, updated2.Balance)
}

// Chuyển qua lại A->B và B->A cùng lúc: nếu code sai thứ tự khóa sẽ bị DEADLOCK
func TestTransferTxDeadlock(t *testing.T) {
	store := NewStore(testDB)
	account1 := createRandomAccount(t)
	account2 := createRandomAccount(t)

	n := 10
	amount := int64(10)
	errs := make(chan error)

	for i := 0; i < n; i++ {
		fromID, toID := account1.ID, account2.ID
		if i%2 == 1 {
			fromID, toID = account2.ID, account1.ID
		}
		go func() {
			_, err := store.TransferTx(context.Background(), TransferTxParams{
				FromAccountID: fromID, ToAccountID: toID, Amount: amount,
			})
			errs <- err
		}()
	}

	for i := 0; i < n; i++ {
		require.NoError(t, <-errs)
	}

	updated1, err := store.GetAccount(context.Background(), account1.ID)
	require.NoError(t, err)
	updated2, err := store.GetAccount(context.Background(), account2.ID)
	require.NoError(t, err)
	// Chuyển qua 5 lần, chuyển lại 5 lần => số dư không đổi
	require.Equal(t, account1.Balance, updated1.Balance)
	require.Equal(t, account2.Balance, updated2.Balance)
}
