package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"

	"github.com/alexeykiselev/waves-invoker/internal"
	"github.com/ccoveille/go-safecast"
	"github.com/wavesplatform/gowaves/pkg/crypto"
	"github.com/wavesplatform/gowaves/pkg/proto"
)

var version = "0.0.0"

const (
	defaultFee = 10000
)

func main() {
	if err := run(); err != nil {
		slog.Error("Execution failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	// Parse command line parameters.
	var (
		nodeURL         string
		accountSK       string
		contractAddress string
		function        string
		args            internal.Args
		payments        internal.Payments
		fee             int64
		timestamp       string
		verbose         bool
		dryRun          bool
		showHelp        bool
		showVersion     bool
	)
	flag.StringVar(&nodeURL, "node", "http://localhost:6869", "Node REST API endpoint")
	flag.StringVar(&accountSK, "private-key", "", "Base58-encoded private key of the sender account")
	flag.StringVar(&contractAddress, "dapp", "", "Target dApp address or alias")
	flag.StringVar(&function, "func", "", "Function name to invoke")
	flag.Var(&args, "arg", "Function argument in format <type>:<value>, can be repeated")
	flag.Var(&payments, "payment", "Payment in format <amount>:<asset-id>, e.g. 100000:WAVES. Can be repeated.")
	flag.Int64Var(&fee, "fee", defaultFee, "Transaction fee in wavelets (default: 100000 = 0.001 WAVES)")
	flag.StringVar(&timestamp, "timestamp", "now", "Transaction timestamp. Can be absolute in time only format (13:23:37) or relative (+5s, +10m, +1h).")
	flag.BoolVar(&verbose, "verbose", false, "Enable verbose logging")
	flag.BoolVar(&dryRun, "dry-run", false, "Build and print the transaction without broadcasting")
	flag.BoolVar(&showHelp, "help", false, "Show this help message and exit")
	flag.BoolVar(&showVersion, "version", false, "Show version information and exit")
	flag.Parse()

	// Setup logger.
	slog.SetDefault(slog.New(internal.NewPrettyHandler(verbose)))

	// Validate parameters.
	if showHelp {
		flag.Usage()
		return nil
	}
	if showVersion {
		slog.Info("Waves Invoker", "version", version)
		return nil
	}
	nu, err := internal.CheckURL(nodeURL)
	if err != nil {
		return err
	}
	sk, err := crypto.NewSecretKeyFromBase58(accountSK)
	if err != nil {
		return fmt.Errorf("ivalid private key: %w", err)
	}
	rcp, err := proto.NewRecipientFromString(contractAddress)
	if err != nil {
		return fmt.Errorf("invalid recipient contract address or alias %q: %w", contractAddress, err)
	}
	if err := internal.CheckIdentifier(function); err != nil {
		return errors.Join(internal.ErrInvalidFunction, err)
	}
	as, err := internal.ParseArguments(args)
	if err != nil {
		return fmt.Errorf("invalid arguments: %w", err)
	}
	call, err := internal.BuildFunctionCall(function, as)
	if err != nil {
		return fmt.Errorf("failed to build function call:  %w", err)
	}
	pmts, err := internal.ParsePayments(payments)
	if err != nil {
		return fmt.Errorf("invalid payments: %w", err)
	}
	f, err := safecast.ToUint64(fee)
	if err != nil {
		return fmt.Errorf("invalid fee: %w", err)
	}
	ts, err := internal.ParseTimestamp(timestamp)
	if err != nil {
		return fmt.Errorf("invalid timestam: %w", err)
	}
	ctx, done := signal.NotifyContext(context.Background(), os.Interrupt)
	defer done()

	// Create and run the invoke.
	return internal.Invoke(ctx, nu, sk, rcp, call, pmts, f, ts)
}
