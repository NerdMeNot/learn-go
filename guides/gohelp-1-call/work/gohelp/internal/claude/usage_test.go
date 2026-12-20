package claude

import (
	"math"
	"strings"
	"testing"
)

func TestCostPricesAllFourKindsOfToken(t *testing.T) {
	// 1,200 fresh input tokens, 20,000 read from cache, 800 output, on Sonnet 5.5:
	// 1,200 x $2/M + 20,000 x $0.10/M + 800 x $10/M = 0.0024 + 0.0020 + 0.0080 = $0.0124
	u := Usage{InputTokens: 1200, CacheReadInputTokens: 20000, OutputTokens: 800}
	got, ok := Cost("claude-sonnet-5-5", u)
	if !ok || math.Abs(got-0.0124) > 1e-9 {
		t.Errorf("Cost = %v, %v, want 0.0124", got, ok)
	}
	// The trap: pricing only input_tokens and output_tokens says $0.0104.
	naive := float64(u.InputTokens)*2/1e6 + float64(u.OutputTokens)*10/1e6
	if math.Abs(naive-0.0104) > 1e-9 || math.Abs(naive-got) < 1e-6 {
		t.Errorf("naive = %v", naive)
	}
	// And cache writes have their own price.
	got, _ = Cost("claude-sonnet-5-5", Usage{CacheCreationInputTokens: 1_000_000})
	if math.Abs(got-2.50) > 1e-9 {
		t.Errorf("a million cache-write tokens cost %v, want 2.50", got)
	}
}

func TestCostUnknownModelIsUnknownNotZero(t *testing.T) {
	if d, ok := Cost("claude-something-new", Usage{InputTokens: 10}); ok || d != 0 {
		t.Errorf("Cost = %v, %v", d, ok)
	}
	if s := Summary("claude-something-new", Usage{InputTokens: 10}); !strings.Contains(s, "cost unknown") {
		t.Errorf("Summary = %q", s)
	}
}

func TestHaikuLongPromptTier(t *testing.T) {
	short, _ := Cost("claude-haiku-5-5", Usage{InputTokens: 100_000})
	long, _ := Cost("claude-haiku-5-5", Usage{InputTokens: 100_001})
	if math.Abs(short-0.01) > 1e-9 || long < 0.05 {
		t.Errorf("short=%v long=%v: a prompt over 100,000 tokens is priced at the higher tier", short, long)
	}
}

func TestUsageAdd(t *testing.T) {
	a := Usage{1, 2, 3, 4}.Add(Usage{10, 20, 30, 40})
	if a != (Usage{11, 22, 33, 44}) || a.TotalInput() != 11+33+44 {
		t.Errorf("a = %+v", a)
	}
}
