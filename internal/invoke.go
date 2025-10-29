package internal

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/ccoveille/go-safecast"
	"github.com/wavesplatform/gowaves/pkg/client"
	"github.com/wavesplatform/gowaves/pkg/crypto"
	"github.com/wavesplatform/gowaves/pkg/proto"
)

func BuildFunctionCall(fn string, args []Argument) (proto.FunctionCall, error) {
	fargs := make(proto.Arguments, len(args))
	for i, arg := range args {
		var err error
		fargs[i], err = arg.ToFunctionArgument()
		if err != nil {
			return proto.FunctionCall{}, fmt.Errorf("failed to build function call: %w", err)
		}
	}
	return proto.NewFunctionCall(fn, fargs), nil
}

func Invoke(ctx context.Context, node *url.URL, sk crypto.SecretKey, dapp proto.Recipient, call proto.FunctionCall, payments proto.ScriptPayments, fee uint64, timestamp time.Time) error {
	if node == nil {
		return errors.New("empty node URL")
	}
	cl, err := client.NewClient(client.Options{BaseUrl: node.String(), Client: &http.Client{}})
	if err != nil {
		return fmt.Errorf("failed to create node client: %w", err)
	}
	scheme, err := getScheme(ctx, cl)
	if err != nil {
		return err
	}
	pk := crypto.GeneratePublicKey(sk)
	waves := proto.NewOptionalAssetWaves()
	ts, err := safecast.ToUint64(timestamp.UnixMilli())
	if err != nil {
		return fmt.Errorf("invalid timestamp: %w", err)
	}
	inv := proto.NewUnsignedInvokeScriptWithProofs(proto.MaxInvokeScriptTransactionVersion, pk, dapp, call, payments, waves, fee, ts)

	if sErr := inv.Sign(scheme, sk); sErr != nil {
		return fmt.Errorf("failed to signe invocation transaction: %w", sErr)
	}
	return nil
}

func getScheme(ctx context.Context, cl *client.Client) (proto.Scheme, error) {
	b, _, err := cl.Blocks.Last(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to get blockchain scheme from node %q: %w", cl.GetOptions().BaseUrl, err)
	}
	return b.Generator.Bytes()[1], nil
}
