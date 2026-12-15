package deploy_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestProductionRuntimeContractDocumentMatchesItsRenderedValues(t *testing.T) {
	directory := productionDeployDirectory(t)
	raw, err := os.ReadFile(filepath.Join(directory, "production-runtime-contract.json"))
	if err != nil {
		t.Fatal(err)
	}
	var contract productionContract
	if err := json.Unmarshal(raw, &contract); err != nil {
		t.Fatal(err)
	}
	document, err := os.ReadFile(filepath.Join(directory, "production-runtime-contract.md"))
	if err != nil {
		t.Fatal(err)
	}
	rows := map[string][]string{}
	for _, line := range strings.Split(string(document), "\n") {
		cells := strings.Split(strings.Trim(line, "|"), "|")
		if !strings.HasPrefix(line, "|") || len(cells) != 8 {
			continue
		}
		for index := range cells {
			cells[index] = strings.TrimSpace(cells[index])
		}
		name, _, _ := strings.Cut(strings.Trim(cells[0], "`"), " ")
		rows[name] = cells
	}
	leadingNumber := func(cell string) int {
		digits, _, _ := strings.Cut(cell, " ")
		number, err := strconv.Atoi(digits)
		if err != nil {
			return -1
		}
		return number
	}
	for _, runtime := range contract.Runtimes {
		cells, ok := rows[runtime.Name]
		if !ok {
			t.Errorf("production-runtime-contract.md has no runtime table row for %s", runtime.Name)
			continue
		}
		for _, column := range []struct {
			name string
			cell string
			want int
		}{
			{"Min", cells[4], runtime.MinimumInstances},
			{"Max", cells[5], runtime.MaximumInstances},
			{"Pool max", cells[6], runtime.PoolMaximum},
			{"Direct", cells[7], runtime.DedicatedConnections},
		} {
			if got := leadingNumber(column.cell); got != column.want {
				t.Errorf("production-runtime-contract.md %s row: %s = %q, contract JSON says %d",
					runtime.Name, column.name, column.cell, column.want)
			}
		}
		if runtime.Kind == "service" && leadingNumber(cells[3]) != runtime.Concurrency {
			t.Errorf("production-runtime-contract.md %s row: Concurrency = %q, contract JSON says %d",
				runtime.Name, cells[3], runtime.Concurrency)
		}
	}
	required := strconv.Itoa(contract.RequiredDatabaseConnections)
	for _, sentence := range []string{
		"required usable application connections         " + required,
		"unless at least " + required + " connections are measured usable",
		"USABLE_DATABASE_CONNECTIONS=" + required + " \\",
	} {
		if !strings.Contains(string(document), sentence) {
			t.Errorf("production-runtime-contract.md does not state %q", sentence)
		}
	}
}
