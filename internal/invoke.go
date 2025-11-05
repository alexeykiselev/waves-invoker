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

func CreateClient(node *url.URL) (*client.Client, error) {
	if node == nil {
		return nil, errors.New("empty node URL")
	}
	cl, err := client.NewClient(client.Options{BaseUrl: node.String(), Client: &http.Client{}})
	if err != nil {
		return nil, fmt.Errorf("failed to create node client: %w", err)
	}
	return cl, nil
}

func Invoke(ctx context.Context, cl *client.Client, inv *proto.InvokeScriptWithProofs) error {
	if cl == nil {
		return errors.New("empty node client")
	}
	_, err := cl.Transactions.Broadcast(ctx, inv)
	if err != nil {
		return fmt.Errorf("failed to broadcast transaction: %w", err)
	}
	return nil
}

func CreateInvocation(scheme proto.Scheme, sk crypto.SecretKey, dapp proto.Recipient, call proto.FunctionCall, payments proto.ScriptPayments, fee uint64, timestamp time.Time) (*proto.InvokeScriptWithProofs, error) {
	pk := crypto.GeneratePublicKey(sk)
	waves := proto.NewOptionalAssetWaves()
	ts, err := safecast.ToUint64(timestamp.UnixMilli())
	if err != nil {
		return nil, fmt.Errorf("invalid timestamp: %w", err)
	}
	inv := proto.NewUnsignedInvokeScriptWithProofs(proto.MaxInvokeScriptTransactionVersion, pk, dapp, call, payments, waves, fee, ts)

	if sErr := inv.Sign(scheme, sk); sErr != nil {
		return nil, fmt.Errorf("failed to sign invocation transaction: %w", sErr)
	}
	return inv, nil
}

func GetScheme(ctx context.Context, cl *client.Client) (proto.Scheme, error) {
	b, _, err := cl.Blocks.Last(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to get blockchain scheme from node %q: %w", cl.GetOptions().BaseUrl, err)
	}
	return b.Generator.Bytes()[1], nil
}
