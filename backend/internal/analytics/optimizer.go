package analytics

import (
	"fmt"

	"github.com/manubodhi/digital-marketing-assistant/backend/internal/platform/database/db"
)

type CandidateRecommendation struct {
	Category        string
	Severity        string
	Title           string
	Rationale       string
	SuggestedAction string
	AutoApplyRule   string
}

// DetectOptimizationOpportunities analyzes aggregated channel metrics for ad fatigue,
// CPL anomalies, budget reallocation, and organic boost opportunities.
func DetectOptimizationOpportunities(metrics []db.CampaignMetricsDaily) []CandidateRecommendation {
	type agg struct {
		spend       float64
		impressions int64
		clicks      int64
		leads       int64
		conversions int64
		revenue     float64
		engagement  int64
	}
	byChannel := make(map[string]*agg)
	for _, m := range metrics {
		a, ok := byChannel[m.Channel]
		if !ok {
			a = &agg{}
			byChannel[m.Channel] = a
		}
		a.spend += m.Spend
		a.impressions += m.Impressions
		a.clicks += m.Clicks
		a.leads += m.LeadsCount
		a.conversions += m.Conversions
		a.revenue += m.Revenue
		a.engagement += m.Engagement
	}

	var recs []CandidateRecommendation

	for ch, a := range byChannel {
		if ch == "organic" || ch == "leads" {
			continue
		}
		ctr := 0.0
		if a.impressions > 0 {
			ctr = (float64(a.clicks) / float64(a.impressions)) * 100.0
		}
		roas := 0.0
		if a.spend > 0 {
			roas = a.revenue / a.spend
		}

		// 1. Ad Fatigue Detection: High impressions with CTR < 1.0%
		if a.impressions >= 1000 && ctr < 1.0 {
			recs = append(recs, CandidateRecommendation{
				Category:        "ad_fatigue",
				Severity:        "high",
				Title:           fmt.Sprintf("Ad fatigue detected on %s (CTR %.2f%%)", ch, ctr),
				Rationale:       fmt.Sprintf("%s ads served %d impressions with only %.2f%% CTR, indicating creative saturation.", ch, a.impressions, ctr),
				SuggestedAction: fmt.Sprintf("Generate 2 fresh poster variants in Creative Studio and rotate %s ad creative.", ch),
				AutoApplyRule:   "pause_if_ctr_below_0_5",
			})
		}

		// 2. CPL Anomaly: Meaningful spend with zero leads/conversions
		if a.spend >= 50 && a.leads == 0 && a.conversions == 0 {
			recs = append(recs, CandidateRecommendation{
				Category:        "cpl_anomaly",
				Severity:        "high",
				Title:           fmt.Sprintf("Zero-lead spend alert on %s ($%.2f spent)", ch, a.spend),
				Rationale:       fmt.Sprintf("$%.2f spent on %s without capturing leads or conversions.", a.spend, ch),
				SuggestedAction: fmt.Sprintf("Pause underperforming %s ad set and tighten audience targeting.", ch),
				AutoApplyRule:   "cap_daily_budget_50pct",
			})
		}

		// 3. Budget Reallocation: Strong ROAS >= 2.5x
		if roas >= 2.5 && a.spend >= 20 {
			recs = append(recs, CandidateRecommendation{
				Category:        "budget_reallocation",
				Severity:        "medium",
				Title:           fmt.Sprintf("Scale %s budget (%.2fx ROAS)", ch, roas),
				Rationale:       fmt.Sprintf("%s is delivering %.2fx ROAS across %d conversions.", ch, roas, a.conversions),
				SuggestedAction: fmt.Sprintf("Increase %s daily budget by 20%% to capture additional high-intent demand.", ch),
				AutoApplyRule:   "scale_budget_20pct",
			})
		}
	}

	if org, ok := byChannel["organic"]; ok && org.engagement >= 50 {
		recs = append(recs, CandidateRecommendation{
			Category:        "organic_boost",
			Severity:        "low",
			Title:           "Boost top-performing organic post",
			Rationale:       fmt.Sprintf("Organic content generated %d engagements; promoting it as a Meta/WhatsApp ad can lower CPL.", org.engagement),
			SuggestedAction: "Launch a Traffic or Lead Gen campaign using your highest-engagement creative.",
			AutoApplyRule:   "manual",
		})
	}

	return recs
}
