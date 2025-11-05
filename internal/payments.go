package internal

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/wavesplatform/gowaves/pkg/proto"
)

func ParsePayments(payments Payments) (proto.ScriptPayments, error) {
	r := make([]proto.ScriptPayment, len(payments))
	for i, p := range payments {
		var err error
		r[i], err = parsePayment(p)
		if err != nil {
			return nil, fmt.Errorf("failed to parse payment %d %q: %w", i+1, p, err)
		}
	}
	return r, nil
}

func parsePayment(s string) (proto.ScriptPayment, error) {
	p1, p2, _ := strings.Cut(s, separator)
	amount, err := strconv.ParseUint(p1, 10, 64)
	if err != nil {
		return proto.ScriptPayment{}, fmt.Errorf("invalid amount %q: %w", p1, err)
	}
	asset, err := proto.NewOptionalAssetFromString(p2)
	if err != nil {
		return proto.ScriptPayment{}, fmt.Errorf("invalid asset %q: %w", p2, err)
	}
	return proto.ScriptPayment{Amount: amount, Asset: *asset}, nil
}
