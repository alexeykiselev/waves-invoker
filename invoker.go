package main

import (
	"errors"
	"flag"
	"log/slog"
	"os"

	"github.com/alexeykiselev/waves-invoker/internal"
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
	flag.StringVar(&timestamp, "timestamp", "", "Transaction timestamp (default: current time)")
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
	if accountSK == "" {
		return internal.ErrNoPrivateKey
	}
	if contractAddress == "" {
		return internal.ErrNoDApp
	}
	if err := internal.CheckIdentifier(function); err != nil {
		return errors.Join(internal.ErrInvalidFunction, err)
	}
	if function == "" {
		return internal.ErrInvalidFunction
	}

	// Create and run the invoker.
	/* invoker, err := internal.NewInvoker(nodeURL, accountSK)
	if err != nil {
		return err
	}
	err = invoker.Invoke(contractAddress, function, args, payments, fee, timestamp, dryRun)
	if err != nil {
		return err
	} */
	return nil
}
