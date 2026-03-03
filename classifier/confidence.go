package classifier

// mergeConfidence blends the rule engine's confidence with the LLM's
// confidence to produce a final value.
//
// Design:
//   - When rules are certain (high rule confidence, rule says reject), trust rules.
//   - When the LLM ran, weight it more heavily because it has full context.
//   - Inferred fields (deadline inferred by rules, not stated explicitly) get a
//     small confidence penalty.
func mergeConfidence(ruleConf, llmConf float64, hasInferredDeadline bool) float64 {
	// If the LLM wasn't called, rule confidence is the result.
	if llmConf == 0 {
		return clamp01(ruleConf)
	}

	// Weighted blend: LLM gets 70%, rules 30%.
	merged := 0.70*llmConf + 0.30*ruleConf

	// Penalty for deadline that was inferred by rules, not stated in the signal.
	if hasInferredDeadline {
		merged -= 0.05
	}

	return clamp01(merged)
}

// clamp01 constrains a float64 to [0.0, 1.0].
func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
