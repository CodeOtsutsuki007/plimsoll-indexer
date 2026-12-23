package api

import (
	"context"
	"net/http"
	"time"

	"github.com/plimsoll-protocol/plimsoll-indexer/internal/coverage"
)

type credibilityWeightJSON struct {
	Reporter       string    `json:"reporter"`
	Name           *string   `json:"name"`
	Tier           string    `json:"tier"`
	ReportCount    int       `json:"report_count"`
	LastReportAsOf time.Time `json:"last_report_as_of"`
	Stake          *string   `json:"stake"`
	WeightBps      *uint32   `json:"weight_bps"`
}

type credibilityWeightsJSON struct {
	SAC        string                  `json:"sac"`
	MinTier    string                  `json:"min_tier"`
	TotalStake string                  `json:"total_stake"`
	Reporters  []credibilityWeightJSON `json:"reporters"`
}

// credibilityWeights shows how the stake behind an asset's reserve reports is
// spread over the reporters who signed them. It describes the reporters and
// does not change the asset's coverage, which the contract does not weight.
func (s *Server) credibilityWeights(w http.ResponseWriter, r *http.Request) {
	sac, ok := parseSAC(w, r)
	if !ok {
		return
	}
	minTier, ok := parseTier(w, r)
	if !ok {
		return
	}
	if !s.requireAsset(w, r, sac) {
		return
	}
	stakes, err := s.Store.AssetReporterStakes(r.Context(), sac, minTier)
	if err != nil {
		s.fail(w, err)
		return
	}
	total, weights := coverage.CredibilityWeights(stakes)
	out := credibilityWeightsJSON{
		SAC:        sac,
		MinTier:    coverage.TierName(minTier),
		TotalStake: total.String(),
		Reporters:  make([]credibilityWeightJSON, 0, len(weights)),
	}
	for _, cw := range weights {
		item := credibilityWeightJSON{
			Reporter:       cw.Reporter,
			Name:           cw.Name,
			Tier:           coverage.TierName(cw.Tier),
			ReportCount:    cw.ReportCount,
			LastReportAsOf: cw.LastReportAsOf.UTC(),
			WeightBps:      cw.Bps,
		}
		if cw.Stake != nil {
			stake := cw.Stake.String()
			item.Stake = &stake
		}
		out.Reporters = append(out.Reporters, item)
	}
	writeJSON(w, http.StatusOK, out)
}

func isValidAddress(address string) bool {
	return len(address) == 56 && (address[0] == 'G' || address[0] == 'C')
}

func failInvalidRequest(w http.ResponseWriter, msg string) {
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": msg})
}

func failNotFound(w http.ResponseWriter, msg string) {
	writeJSON(w, http.StatusNotFound, map[string]string{"error": msg})
}

func (s *Server) latestReporterReport(w http.ResponseWriter, r *http.Request) {
	address := r.PathValue("address")
	if !isValidAddress(address) {
		failInvalidRequest(w, "invalid reporter address")
		return
	}
	report, found, err := s.Store.LatestReporterReport(r.Context(), address)
	if err != nil {
		s.fail(w, err)
		return
	}
	if !found {
		failNotFound(w, "reporter not found or no reports")
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (s *Server) assetReportCount(w http.ResponseWriter, r *http.Request) {
	sac, ok := parseSAC(w, r)
	if !ok {
		return
	}
	if !s.requireAsset(w, r, sac) {
		return
	}
	count, err := s.Store.AssetReportCount(r.Context(), sac)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int64{"count": count})
}

func (s *Server) assetSupplyHistory(w http.ResponseWriter, r *http.Request) {
	sac, ok := parseSAC(w, r)
	if !ok {
		return
	}
	if !s.requireAsset(w, r, sac) {
		return
	}
	history, err := s.Store.AssetSupplyHistory(r.Context(), sac)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, history)
}

type Store interface {
	AssetReporterStakes(ctx context.Context, sac string, minTier uint32) ([]coverage.ReporterStake, error)
	LatestReporterReport(ctx context.Context, address string) (any, bool, error)
	AssetReportCount(ctx context.Context, sac string) (int64, error)
	AssetSupplyHistory(ctx context.Context, sac string) (any, error)
}
