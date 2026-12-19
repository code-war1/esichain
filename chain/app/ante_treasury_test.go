package app

import (
	"strings"
	"testing"
	"time"

	sdkmath "cosmossdk.io/math"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
	ibctransfertypes "github.com/cosmos/ibc-go/v11/modules/apps/transfer/types"
	"github.com/stretchr/testify/require"
)

func newTreasuryTestCodec() codec.Codec {
	ir := codectypes.NewInterfaceRegistry()
	banktypes.RegisterInterfaces(ir)
	distrtypes.RegisterInterfaces(ir)
	govv1.RegisterInterfaces(ir)
	stakingtypes.RegisterInterfaces(ir)
	ibctransfertypes.RegisterInterfaces(ir)
	return codec.NewProtoCodec(ir)
}

func TestL37_TreasuryOptionBDecorator(t *testing.T) {
	cdc := newTreasuryTestCodec()
	treasuryAcc, _ := makeTestAddr(0x44)
	treasuryUpper := strings.ToUpper(treasuryAcc)
	otherAcc, otherVal := makeTestAddr(0x99)

	cliffEnd := time.Date(2027, 12, 19, 0, 0, 0, 0, time.UTC)
	beforeCliff := cliffEnd.Add(-24 * time.Hour)
	afterCliff := cliffEnd.Add(24 * time.Hour)

	env := newMintTestEnv(t, testESI(1_200_000_000), 100, true)
	require.NoError(t, env.stateKeeper.InitGenesis(env.ctx, ESIStateGenesis{
		TotalEverMinted:     testESI(1_200_000_000).String(),
		VestingCliffEndTime: cliffEnd.Unix(),
		TreasuryAddress:     treasuryAcc,
	}))

	// Export/import round-trip preserves canonical lowercase treasury_address.
	exported, err := env.stateKeeper.ExportGenesis(env.ctx)
	require.NoError(t, err)
	require.Equal(t, treasuryAcc, exported.TreasuryAddress)

	dec := NewTreasuryOptionBDecorator(env.stateKeeper, cdc)
	oneCoin := sdk.NewCoins(sdk.NewCoin(ESIBondDenom, sdkmath.NewInt(1_000_000)))

	// All forbidden message types from treasury (both lowercase and uppercase ESI1...)
	// must be REFUSED both before AND after the cliff.
	for _, phase := range []struct {
		name string
		ts   time.Time
	}{
		{"before_cliff", beforeCliff},
		{"after_cliff", afterCliff},
	} {
		ctx := env.ctx.WithBlockTime(phase.ts)

		for _, variant := range []struct {
			name string
			addr string
		}{
			{"lowercase", treasuryAcc},
			{"uppercase", treasuryUpper},
		} {
			forbidden := []struct {
				name string
				msg  sdk.Msg
			}{
				{"MsgSend", &banktypes.MsgSend{FromAddress: variant.addr, ToAddress: otherAcc, Amount: oneCoin}},
				{"MsgDelegate", &stakingtypes.MsgDelegate{DelegatorAddress: variant.addr, ValidatorAddress: otherVal, Amount: oneCoin[0]}},
				{"MsgVote", &govv1.MsgVote{ProposalId: 1, Voter: variant.addr, Option: govv1.VoteOption_VOTE_OPTION_YES}},
				{"MsgSubmitProposal", &govv1.MsgSubmitProposal{Proposer: variant.addr, InitialDeposit: oneCoin}},
				{"IBC_MsgTransfer", &ibctransfertypes.MsgTransfer{SourcePort: "transfer", SourceChannel: "channel-0", Sender: variant.addr, Receiver: otherAcc, Token: oneCoin[0]}},
			}

			for _, tc := range forbidden {
				t.Run(phase.name+"_"+variant.name+"_top_"+tc.name, func(t *testing.T) {
					_, err := dec.AnteHandle(ctx, mockTx{msgs: []sdk.Msg{tc.msg}}, false, noopAnteNext)
					require.Error(t, err, "expected %s from treasury (%s, %s) to be refused", tc.name, variant.name, phase.name)
					require.ErrorContains(t, err, "treasury Option B (L37)")
				})

				// Also verify nested inside a gov MsgSubmitProposal submitted by another account!
				t.Run(phase.name+"_"+variant.name+"_nested_"+tc.name, func(t *testing.T) {
					innerAny := mustPackAny(t, tc.msg)
					prop := &govv1.MsgSubmitProposal{
						Proposer: otherAcc,
						Messages: []*codectypes.Any{innerAny},
					}
					_, err := dec.AnteHandle(ctx, mockTx{msgs: []sdk.Msg{prop}}, false, noopAnteNext)
					require.Error(t, err, "expected nested %s from treasury (%s, %s) to be refused", tc.name, variant.name, phase.name)
					require.ErrorContains(t, err, "treasury Option B (L37)")
				})
			}
		}

		// MsgFundCommunityPool with depositor == treasury MUST be ACCEPTED both before and after cliff!
		t.Run(phase.name+"_MsgFundCommunityPool_allowed", func(t *testing.T) {
			msg := &distrtypes.MsgFundCommunityPool{
				Depositor: treasuryAcc,
				Amount:    oneCoin,
			}
			_, err := dec.AnteHandle(ctx, mockTx{msgs: []sdk.Msg{msg}}, false, noopAnteNext)
			require.NoError(t, err)
		})

		// Bundling MsgFundCommunityPool with any other msg in the same tx MUST be REFUSED!
		t.Run(phase.name+"_MsgFundCommunityPool_plus_MsgSend_refused", func(t *testing.T) {
			fund := &distrtypes.MsgFundCommunityPool{Depositor: treasuryAcc, Amount: oneCoin}
			send := &banktypes.MsgSend{FromAddress: otherAcc, ToAddress: otherAcc, Amount: oneCoin}
			_, err := dec.AnteHandle(ctx, mockTx{msgs: []sdk.Msg{fund, send}}, false, noopAnteNext)
			require.Error(t, err)
			require.ErrorContains(t, err, "treasury Option B (L37)")
		})

		// Non-treasury account sending normal MsgSend MUST be ACCEPTED!
		t.Run(phase.name+"_other_account_MsgSend_allowed", func(t *testing.T) {
			send := &banktypes.MsgSend{FromAddress: otherAcc, ToAddress: treasuryAcc, Amount: oneCoin}
			_, err := dec.AnteHandle(ctx, mockTx{msgs: []sdk.Msg{send}}, false, noopAnteNext)
			require.NoError(t, err)
		})
	}

	// Missing treasury_address in esistate MUST fail closed!
	t.Run("missing_treasury_address_fails_closed", func(t *testing.T) {
		envMissing := newMintTestEnv(t, testESI(1_200_000_000), 100, true)
		decMissing := NewTreasuryOptionBDecorator(envMissing.stateKeeper, cdc)
		send := &banktypes.MsgSend{FromAddress: otherAcc, ToAddress: otherAcc, Amount: oneCoin}
		_, err := decMissing.AnteHandle(envMissing.ctx, mockTx{msgs: []sdk.Msg{send}}, false, noopAnteNext)
		require.Error(t, err)
		require.ErrorContains(t, err, "treasury_address is missing from esistate")
	})

	// Genesis validation rejects missing, uppercase, wrong-prefix, or malformed treasury_address!
	t.Run("genesis_validation_treasury_address", func(t *testing.T) {
		require.ErrorContains(t, ESIStateGenesis{TotalEverMinted: "100"}.Validate(), "treasury_address must not be empty")
		require.ErrorContains(t, ESIStateGenesis{TotalEverMinted: "100", TreasuryAddress: treasuryUpper}.Validate(), "canonical lowercase")
		require.ErrorContains(t, ESIStateGenesis{TotalEverMinted: "100", TreasuryAddress: "cosmos1qqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqnrql8a"}.Validate(), "unexpected bech32 prefix")
		require.ErrorContains(t, ESIStateGenesis{TotalEverMinted: "100", TreasuryAddress: "not-bech32"}.Validate(), "invalid treasury_address")
		require.NoError(t, ESIStateGenesis{TotalEverMinted: "100", TreasuryAddress: treasuryAcc}.Validate())
	})
}
