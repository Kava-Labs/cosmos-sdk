package simapp

import (
	"encoding/hex"
	"math/rand"
	"testing"

	abci "github.com/cometbft/cometbft/abci/types"
	tmproto "github.com/cometbft/cometbft/proto/tendermint/types"
	tmtypes "github.com/cometbft/cometbft/types"
	"github.com/stretchr/testify/require"

	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	"github.com/cosmos/cosmos-sdk/testutil/mock"
	"github.com/cosmos/cosmos-sdk/testutil/sims"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/cosmos/cosmos-sdk/types/tx"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/cosmos/cosmos-sdk/x/authz"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	"github.com/cosmos/cosmos-sdk/x/crisis"
	"github.com/cosmos/cosmos-sdk/x/crisis/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	gov "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
)

func TestCrisisRoutes(t *testing.T) {
	app := Setup(t, false)
	ctx := app.NewContext(false, tmproto.Header{})
	router := app.MsgServiceRouter()
	require.Nil(t, crisis.AppModuleBasic{}.GetTxCmd())

	// Request bytes from v0.47.17-iavl-v1-kava.1. The response is empty.
	const url = "/cosmos.crisis.v1beta1.MsgVerifyInvariant"
	bz, err := hex.DecodeString("0a2d636f736d6f73316b72756776776d6d6572393539686178307234396e3063" +
		"66673374336464306773716e6d6436120462616e6b1a0c746f74616c2d737570706c79")
	require.NoError(t, err)
	var msg sdk.Msg
	require.NoError(t, app.AppCodec().UnpackAny(&codectypes.Any{TypeUrl: url, Value: bz}, &msg))
	require.IsType(t, &types.MsgVerifyInvariant{}, msg)
	require.Equal(t, "bank/total-supply", msg.(*types.MsgVerifyInvariant).FullInvariantRoute())
	require.Nil(t, router.Handler(msg))
	require.ErrorIs(t, msg.ValidateBasic(), sdkerrors.ErrNotSupported)
	repacked, err := codectypes.NewAnyWithValue(msg)
	require.NoError(t, err)
	require.Equal(t, bz, repacked.Value)
	var response tx.MsgResponse
	require.NoError(t, app.AppCodec().UnpackAny(&codectypes.Any{TypeUrl: url + "Response"}, &response))
	require.IsType(t, &types.MsgVerifyInvariantResponse{}, response)

	amino, err := app.LegacyAmino().MarshalJSON(msg)
	require.NoError(t, err)
	require.Contains(t, string(amino), "cosmos-sdk/MsgVerifyInvariant")
	var decoded sdk.Msg
	require.NoError(t, app.LegacyAmino().UnmarshalJSON(amino, &decoded))
	require.Equal(t, msg, decoded)

	// Grants saved before the upgrade must still decode and be revocable.
	granter := msg.GetSigners()[0]
	grantee := sdk.AccAddress(secp256k1.GenPrivKey().PubKey().Address())
	permission := authz.NewGenericAuthorization(url)
	require.NoError(t, app.AuthzKeeper.SaveGrant(ctx, grantee, granter, permission, nil))
	got, _ := app.AuthzKeeper.GetAuthorization(ctx, grantee, granter, url)
	require.Equal(t, permission, got)
	revoke := authz.NewMsgRevoke(granter, grantee, url)
	revokeHandler := router.Handler(&revoke)
	require.NotNil(t, revokeHandler)
	_, err = revokeHandler(ctx, &revoke)
	require.NoError(t, err)
	got, _ = app.AuthzKeeper.GetAuthorization(ctx, grantee, granter, url)
	require.Nil(t, got)

	update := &types.MsgUpdateParams{
		Authority:   app.CrisisKeeper.GetAuthority(),
		ConstantFee: sdk.NewInt64Coin(sdk.DefaultBondDenom, 1234),
	}
	handler := router.Handler(update)
	require.NotNil(t, handler)
	_, err = handler(ctx, update)
	require.NoError(t, err)
	require.Equal(t, update.ConstantFee, app.CrisisKeeper.GetConstantFee(ctx))
	update.Authority = granter.String()
	update.ConstantFee = sdk.NewInt64Coin(sdk.DefaultBondDenom, 4321)
	_, err = handler(ctx, update)
	require.ErrorIs(t, err, govtypes.ErrInvalidSigner)
	require.Equal(t, sdk.NewInt64Coin(sdk.DefaultBondDenom, 1234), app.CrisisKeeper.GetConstantFee(ctx))
}

func TestCrisisTransactionValidation(t *testing.T) {
	pub, err := mock.NewPV().GetPubKey()
	require.NoError(t, err)
	vals := tmtypes.NewValidatorSet([]*tmtypes.Validator{tmtypes.NewValidator(pub, 1)})
	key := secp256k1.GenPrivKey()
	sender := sdk.AccAddress(key.PubKey().Address())
	account := authtypes.NewBaseAccount(sender, key.PubKey(), 0, 0)
	funds := sdk.NewCoins(sdk.NewInt64Coin(sdk.DefaultBondDenom, 10_000_000))
	balance := banktypes.Balance{Address: sender.String(), Coins: funds}
	app := SetupWithGenesisValSet(t, vals, []authtypes.GenesisAccount{account}, balance)
	ctx := app.NewContext(false, tmproto.Header{})
	number := app.AccountKeeper.GetAccount(ctx, sender).GetAccountNumber()
	recipient := sdk.AccAddress(secp256k1.GenPrivKey().PubKey().Address())
	fee := sdk.NewCoins(sdk.NewInt64Coin(sdk.DefaultBondDenom, 17))
	verify := types.NewMsgVerifyInvariant(sender, "bank", "total-supply")
	send := banktypes.NewMsgSend(sender, recipient, fee)
	delegated := types.NewMsgVerifyInvariant(recipient, "bank", "total-supply")
	permission := authz.NewGenericAuthorization(sdk.MsgTypeURL(delegated))
	require.NoError(t, app.AuthzKeeper.SaveGrant(ctx, sender, recipient, permission, nil))
	exec := authz.NewMsgExec(sender, []sdk.Msg{delegated})
	nested := authz.NewMsgExec(sender, []sdk.Msg{&exec})
	request := types.NewMsgVerifyInvariant(authtypes.NewModuleAddress(govtypes.ModuleName), "bank", "total-supply")
	proposal, err := gov.NewMsgSubmitProposal([]sdk.Msg{request}, nil, sender.String(), "", "Check", "Check")
	require.NoError(t, err)

	sign := func(t *testing.T, msgs ...sdk.Msg) []byte {
		t.Helper()
		signed, err := sims.GenSignedMockTx(rand.New(rand.NewSource(1)), app.TxConfig(), msgs, fee,
			200_000, "", []uint64{number}, []uint64{0}, key)
		require.NoError(t, err)
		raw, err := app.TxConfig().TxEncoder()(signed)
		require.NoError(t, err)
		return raw
	}

	for _, tc := range []struct {
		name string
		msgs []sdk.Msg
		want *sdkerrors.Error
	}{
		{"direct", []sdk.Msg{verify}, sdkerrors.ErrNotSupported},
		{"first in batch", []sdk.Msg{verify, send}, sdkerrors.ErrNotSupported},
		{"last in batch", []sdk.Msg{send, verify}, sdkerrors.ErrNotSupported},
		{"authz", []sdk.Msg{&exec}, sdkerrors.ErrNotSupported},
		{"nested authz", []sdk.Msg{&nested}, sdkerrors.ErrNotSupported},
		{"governance", []sdk.Msg{proposal}, govtypes.ErrInvalidProposalMsg},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := sign(t, tc.msgs...)
			_, _, err := app.Simulate(raw)
			require.ErrorIs(t, err, tc.want)
			for _, mode := range []abci.CheckTxType{abci.CheckTxType_New, abci.CheckTxType_Recheck} {
				res := app.CheckTx(abci.RequestCheckTx{Tx: raw, Type: mode})
				require.Equal(t, tc.want.ABCICode(), res.Code, res.Log)
				require.Equal(t, tc.want.Codespace(), res.Codespace)
				require.Zero(t, res.GasWanted)
			}
			res := app.DeliverTx(abci.RequestDeliverTx{Tx: raw})
			require.Equal(t, tc.want.ABCICode(), res.Code, res.Log)
			require.Equal(t, tc.want.Codespace(), res.Codespace)
			require.Zero(t, res.GasWanted)
			require.Empty(t, res.Events)
			for _, check := range []bool{true, false} {
				state := app.NewContext(check, tmproto.Header{})
				require.Equal(t, funds, app.BankKeeper.GetAllBalances(state, sender))
				require.Zero(t, app.AccountKeeper.GetAccount(state, sender).GetSequence())
			}
		})
	}

	t.Run("grant by type URL", func(t *testing.T) {
		// A generic grant contains no verification request. Authz checks the
		// route during delivery, after the ordinary fee and sequence update.
		grant, err := authz.NewMsgGrant(sender, recipient, permission, nil)
		require.NoError(t, err)
		raw := sign(t, grant)
		check := app.CheckTx(abci.RequestCheckTx{Tx: raw})
		require.Zero(t, check.Code, check.Log)
		res := app.DeliverTx(abci.RequestDeliverTx{Tx: raw})
		require.Equal(t, sdkerrors.ErrInvalidType.ABCICode(), res.Code, res.Log)
		require.Equal(t, funds.Sub(fee...), app.BankKeeper.GetAllBalances(ctx, sender))
		require.Equal(t, uint64(1), app.AccountKeeper.GetAccount(ctx, sender).GetSequence())
		got, _ := app.AuthzKeeper.GetAuthorization(ctx, recipient, sender, permission.MsgTypeURL())
		require.Nil(t, got)
	})
}
