package claude

import "fmt"

// Usage is what a reply says it cost, in tokens. The four numbers are separate kinds of token with
// separate prices: input_tokens is only the part of the prompt after the last cache breakpoint.
type Usage struct {
	InputTokens              int `json:"input_tokens"`
	OutputTokens             int `json:"output_tokens"`
	CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
	CacheReadInputTokens     int `json:"cache_read_input_tokens"`
}

// Add returns the sum of two usages (the cost of a conversation is the sum of its requests).
func (u Usage) Add(v Usage) Usage {
	return Usage{
		u.InputTokens + v.InputTokens,
		u.OutputTokens + v.OutputTokens,
		u.CacheCreationInputTokens + v.CacheCreationInputTokens,
		u.CacheReadInputTokens + v.CacheReadInputTokens,
	}
}

// TotalInput is every token of the prompt, cached or not.
func (u Usage) TotalInput() int {
	return u.InputTokens + u.CacheCreationInputTokens + u.CacheReadInputTokens
}

// Price is dollars per million tokens, for one model.
type Price struct {
	In, CacheWrite5m, CacheRead, Out float64
	// Over100k, when set, replaces the price for a request whose whole prompt is over 100,000 tokens.
	Over100k *Price
}

// Prices is the price table, from https://platform.claude.com/docs/en/about-claude/pricing as that
// page read on 2026-12-18. Prices change: check the page before you trust this. A model that is not
// here has no cost: Cost says so rather than guessing.
var Prices = map[string]Price{
	"claude-sonnet-5-5": {In: 2, CacheWrite5m: 2.50, CacheRead: 0.10, Out: 10},
	"claude-opus-5-5":   {In: 4, CacheWrite5m: 5, CacheRead: 0.20, Out: 20},
	"claude-haiku-5-5": {In: 0.10, CacheWrite5m: 0.125, CacheRead: 0.01, Out: 0.50,
		Over100k: &Price{In: 0.50, CacheWrite5m: 0.625, CacheRead: 0.05, Out: 2.50}},
}

// Cost adds up the four kinds of token, each at its own price. ok is false when the model has no
// price in the table. Cache writes are priced as the 5-minute kind (the 1-hour kind costs more), and
// batch, fast mode and US-only inference are not modelled: for those the number is a lower bound.
//
// Usage added across several requests (a whole conversation) is priced as if it were one request,
// which is exact for everything except Haiku's over-100k tier.
func Cost(model string, u Usage) (dollars float64, ok bool) {
	p, ok := Prices[model]
	if !ok {
		return 0, false
	}
	if p.Over100k != nil && u.TotalInput() > 100_000 {
		p = *p.Over100k
	}
	perMillion := float64(u.InputTokens)*p.In + float64(u.CacheCreationInputTokens)*p.CacheWrite5m +
		float64(u.CacheReadInputTokens)*p.CacheRead + float64(u.OutputTokens)*p.Out
	return perMillion / 1e6, true
}

// Summary is the one-line cost report: tokens of each kind, and dollars if the model has a price.
func Summary(model string, u Usage) string {
	s := fmt.Sprintf("%d in, %d cache read, %d cache write, %d out", u.InputTokens, u.CacheReadInputTokens, u.CacheCreationInputTokens, u.OutputTokens)
	if d, ok := Cost(model, u); ok {
		return fmt.Sprintf("%s, $%.4f", s, d)
	}
	return s + ", cost unknown (no price for " + model + " in this program)"
}
