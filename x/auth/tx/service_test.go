package tx

import (
	"context"
	"strconv"
	"testing"

	coretypes "github.com/cometbft/cometbft/rpc/core/types"
	cmttypes "github.com/cometbft/cometbft/types"
	"github.com/stretchr/testify/require"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/cosmos/cosmos-sdk/types/query"
	txtypes "github.com/cosmos/cosmos-sdk/types/tx"
)

type blockTxClient struct {
	client.TendermintRPC
	txs cmttypes.Txs
}

func (c blockTxClient) Block(_ context.Context, height *int64) (*coretypes.ResultBlock, error) {
	return &coretypes.ResultBlock{Block: cmttypes.MakeBlock(*height, c.txs, &cmttypes.Commit{}, nil)}, nil
}

func newBlockTxServer(t testing.TB, count int) (txtypes.ServiceServer, cmttypes.Txs) {
	t.Helper()
	registry := codectypes.NewInterfaceRegistry()
	cfg := NewTxConfig(codec.NewProtoCodec(registry), DefaultSignModes)
	txs := make(cmttypes.Txs, count)
	for i := range txs {
		builder := cfg.NewTxBuilder()
		builder.SetMemo(strconv.Itoa(i))
		bz, err := cfg.TxEncoder()(builder.GetTx())
		require.NoError(t, err)
		txs[i] = bz
	}
	clientCtx := client.Context{}.WithClient(blockTxClient{txs: txs}).WithTxConfig(cfg)
	return NewTxServer(clientCtx, nil, registry), txs
}

func TestGetBlockWithTxsPagination(t *testing.T) {
	ctx := sdk.Context{}.WithBlockHeight(1)
	for _, tc := range []struct {
		name      string
		blockSize int
		page      *query.PageRequest
		wantCount int
	}{
		{"empty block", 0, &query.PageRequest{Limit: 256}, 0},
		{"default limit on small block", 2, nil, 2},
		{"default limit on large block", 101, nil, query.DefaultLimit},
		{"explicit zero", 2, &query.PageRequest{}, 0},
		{"partial page", 2, &query.PageRequest{Limit: 1}, 1},
		{"exact limit", 2, &query.PageRequest{Limit: 2}, 2},
		{"limit exceeds block", 2, &query.PageRequest{Limit: 256}, 2},
		{"more than default", 101, &query.PageRequest{Limit: 256}, 101},
		{"last transaction", 3, &query.PageRequest{Offset: 2, Limit: 256}, 1},
		{"reverse from zero", 3, &query.PageRequest{Reverse: true, Limit: 256}, 0},
		{"reverse from last", 3, &query.PageRequest{Reverse: true, Offset: 2, Limit: 256}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server, _ := newBlockTxServer(t, tc.blockSize)
			res, err := server.GetBlockWithTxs(ctx, &txtypes.GetBlockWithTxsRequest{Height: 1, Pagination: tc.page})
			require.NoError(t, err)
			require.Len(t, res.Txs, tc.wantCount)
			// Check capacity before serialization discards it.
			require.LessOrEqual(t, cap(res.Txs), tc.blockSize)
			require.Equal(t, uint64(tc.blockSize), res.Pagination.Total)
			require.Len(t, res.Block.Data.Txs, tc.blockSize)

			index := tc.page.GetOffset()
			for _, tx := range res.Txs {
				require.Equal(t, strconv.FormatUint(index, 10), tx.Body.Memo)
				if tc.page.GetReverse() {
					index--
				} else {
					index++
				}
			}
		})
	}
}

func TestGetBlockWithTxsErrors(t *testing.T) {
	ctx := sdk.Context{}.WithBlockHeight(1)
	server, txs := newBlockTxServer(t, 2)
	req := &txtypes.GetBlockWithTxsRequest{Height: 1, Pagination: &query.PageRequest{Offset: 2, Limit: 256}}
	_, err := server.GetBlockWithTxs(ctx, req)
	require.ErrorIs(t, err, sdkerrors.ErrInvalidRequest)
	require.ErrorContains(t, err, "out of range")

	req.Pagination.Offset = 0
	txs[1] = []byte("invalid")
	_, err = server.GetBlockWithTxs(ctx, req)
	require.ErrorIs(t, err, sdkerrors.ErrTxDecode)
}
