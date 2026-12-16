package runner

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	_ "github.com/lib/pq"
)

type benchmarkQuery struct {
	Name      string
	SQL       string
	Arguments []any
	Write     bool
}

type planNode struct {
	NodeType         string     `json:"Node Type"`
	IndexName        string     `json:"Index Name"`
	ActualRows       float64    `json:"Actual Rows"`
	SharedHitBlocks  int        `json:"Shared Hit Blocks"`
	SharedReadBlocks int        `json:"Shared Read Blocks"`
	Plans            []planNode `json:"Plans"`
}

type executionPlan struct {
	Plan          planNode `json:"Plan"`
	PlanningTime  float64  `json:"Planning Time"`
	ExecutionTime float64  `json:"Execution Time"`
}

type measurement struct {
	Name         string
	MedianMS     float64
	SharedHit    int
	SharedRead   int
	Rows         float64
	Scans        string
	ResultSHA256 string
	SQL          string
	Arguments    []any
}

func measurePhase(ctx context.Context, transaction *sql.Tx, queries []benchmarkQuery, output string) ([]measurement, error) {
	if err := os.MkdirAll(output, 0755); err != nil {
		return nil, err
	}
	var results []measurement
	for _, query := range queries {
		fmt.Printf("%s: %s, прогрев и пять измерений\n", filepath.Base(output), query.Name)
		var plans []executionPlan
		var rawPlans []json.RawMessage
		for run := 0; run < 6; run++ {
			if query.Write {
				if _, err := transaction.ExecContext(ctx, sqlSavepointWrite); err != nil {
					return nil, err
				}
			}
			var content []byte
			err := transaction.QueryRowContext(ctx, strings.ReplaceAll(sqlExplain, "{{query}}", query.SQL), query.Arguments...).Scan(&content)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", query.Name, err)
			}
			if query.Write {
				if _, err := transaction.ExecContext(ctx, sqlRollbackWrite); err != nil {
					return nil, err
				}
			}
			var explained []executionPlan
			if err := json.Unmarshal(content, &explained); err != nil || len(explained) != 1 {
				return nil, fmt.Errorf("неожиданный формат EXPLAIN: %s", content)
			}
			if explained[0].Plan.ActualRows == 0 || (query.Write && explained[0].Plan.ActualRows != 100) {
				return nil, fmt.Errorf("%s: неожиданный размер результата %.0f; проверьте набор и параметры", query.Name, explained[0].Plan.ActualRows)
			}
			if run > 0 {
				plans = append(plans, explained[0])
				rawPlans = append(rawPlans, json.RawMessage(content))
			}
		}
		if err := writeJSON(filepath.Join(output, query.Name+".json"), rawPlans); err != nil {
			return nil, err
		}
		sort.Slice(plans, func(left, right int) bool { return plans[left].ExecutionTime < plans[right].ExecutionTime })
		median := plans[len(plans)/2]
		result := measurement{Name: query.Name, MedianMS: median.ExecutionTime,
			SharedHit: median.Plan.SharedHitBlocks, SharedRead: median.Plan.SharedReadBlocks,
			Rows: median.Plan.ActualRows, Scans: describeScans(median.Plan), SQL: query.SQL, Arguments: query.Arguments}
		if !query.Write {
			var rows []byte
			err := transaction.QueryRowContext(ctx, strings.ReplaceAll(sqlResultHash, "{{query}}", query.SQL), query.Arguments...).Scan(&rows)
			if err != nil {
				return nil, err
			}
			hash := sha256.Sum256(rows)
			result.ResultSHA256 = hex.EncodeToString(hash[:])
		}
		results = append(results, result)
	}
	return results, nil
}

func describeScans(root planNode) string {
	seen := map[string]bool{}
	var visit func(planNode)
	visit = func(node planNode) {
		if strings.Contains(node.NodeType, "Scan") {
			seen[strings.TrimSpace(node.NodeType+" "+node.IndexName)] = true
		}
		for _, child := range node.Plans {
			visit(child)
		}
	}
	visit(root)
	var scans []string
	for scan := range seen {
		scans = append(scans, scan)
	}
	sort.Strings(scans)
	return strings.Join(scans, "; ")
}
