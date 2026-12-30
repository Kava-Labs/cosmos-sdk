package crisis

import (
	"github.com/stretchr/testify/suite"

	"github.com/cosmos/cosmos-sdk/client/tx"
	"github.com/cosmos/cosmos-sdk/testutil/network"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	authclient "github.com/cosmos/cosmos-sdk/x/auth/client"
	"github.com/cosmos/cosmos-sdk/x/crisis/types"
)

type E2ETestSuite struct {
	suite.Suite

	cfg     network.Config
	network *network.Network
}

func NewE2ETestSuite(cfg network.Config) *E2ETestSuite {
	return &E2ETestSuite{cfg: cfg}
}

func (s *E2ETestSuite) SetupSuite() {
	s.T().Log("setting up e2e test suite")

	var err error
	s.network, err = network.New(s.T(), s.T().TempDir(), s.cfg)
	s.Require().NoError(err)

	s.Require().NoError(s.network.WaitForNextBlock())
}

func (s *E2ETestSuite) TearDownSuite() {
	s.T().Log("tearing down e2e test suite")
	s.network.Cleanup()
}

func (s *E2ETestSuite) TestVerifyInvariantRetired() {
	val := s.network.Validators[0]
	ctx := val.ClientCtx

	// Submit signed bytes directly so client-side validation cannot mask a
	// node that still accepts the retired message.
	builder := ctx.TxConfig.NewTxBuilder()
	s.Require().NoError(builder.SetMsgs(types.NewMsgVerifyInvariant(val.Address, "bank", "total-supply")))
	builder.SetFeeAmount(sdk.NewCoins(sdk.NewInt64Coin(s.cfg.BondDenom, 10)))
	builder.SetGasLimit(200000)
	factory := tx.Factory{}.WithChainID(ctx.ChainID).WithKeybase(ctx.Keyring).WithTxConfig(ctx.TxConfig)
	s.Require().NoError(authclient.SignTx(factory, ctx, val.Moniker, builder, false, true))
	bz, err := ctx.TxConfig.TxEncoder()(builder.GetTx())
	s.Require().NoError(err)

	result, err := ctx.BroadcastTxSync(bz)
	s.Require().NoError(err)
	s.Require().Equal(sdkerrors.ErrNotSupported.Codespace(), result.Codespace, result.RawLog)
	s.Require().Equal(sdkerrors.ErrNotSupported.ABCICode(), result.Code, result.RawLog)
}
