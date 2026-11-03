package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"

	"github.com/Aivact/Aivact/pkg/aivact"
)

func Run(ctx context.Context, args []string, out, errout io.Writer) int {
	f := flag.NewFlagSet("aivact", flag.ContinueOnError)
	f.SetOutput(errout)
	config := f.String("config", "", "Operator configuration JSON file")
	version := f.Bool("version", false, "Print version")
	f.Usage = func() {
		fmt.Fprintln(errout, "Aivact: Verify what AI actually did.\nUsage: aivact [global flags] COMMAND\n\nCommands:\n  prepare RECIPE                  Save an approved contract before the actor runs\n  verify TASK_ID [--include-values] Compare a fresh observation with that contract\n  validate-config                 Validate configuration without preparing a task\n  help [COMMAND]                  Show help without loading configuration\n\nGlobal flags (place before COMMAND):")
		f.PrintDefaults()
		fmt.Fprintln(errout, "\nExamples:\n  aivact --config config.json validate-config\n  aivact --config config.json prepare price-update\n  aivact --config config.json verify TASK_ID\n\nExit codes: 0 passed/success; 1 failed verification; 2 unknown/error.\nOutput: JSON reports on stdout; usage and flag errors on stderr.\nPreparation writes protected state. Verification does not modify business data.\nFull evidence may contain sensitive values; use --include-values deliberately.")
	}
	if e := f.Parse(args); e != nil {
		if e == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if *version {
		fmt.Fprintln(out, aivact.Version)
		return 0
	}
	args = f.Args()
	if len(args) > 0 && args[0] == "help" {
		if len(args) == 1 {
			f.Usage()
			return 0
		}
		if len(args) == 2 && commandHelp(args[1], errout) {
			return 0
		}
		f.Usage()
		return 2
	}
	if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") && commandHelp(args[0], errout) {
		return 0
	}
	if *config == "" || len(args) == 0 {
		f.Usage()
		return 2
	}
	var result map[string]any
	var e error
	switch args[0] {
	case "validate-config":
		if len(args) != 1 {
			f.Usage()
			return 2
		}
		e = aivact.ValidateConfig(*config)
		result = map[string]any{"status": "passed", "status_code": aivact.StatusPassed, "configuration": "valid"}
	case "prepare", "verify":
		if len(args) < 2 || len(args) > 3 || (len(args) == 3 && (args[0] != "verify" || args[2] != "--include-values")) {
			f.Usage()
			return 2
		}
		var v *aivact.Verifier
		v, e = aivact.NewVerifier(*config, args[0] == "prepare")
		if e != nil {
			break
		}
		if args[0] == "prepare" {
			result, e = v.Prepare(ctx, args[1])
		} else {
			var include *bool
			if len(args) == 3 {
				x := true
				include = &x
			}
			result, e = v.Verify(ctx, args[1], include)
		}
	default:
		f.Usage()
		return 2
	}
	if e != nil {
		result = map[string]any{"status": "unknown", "error": e.Error()}
	}
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	if enc.Encode(result) != nil {
		return 2
	}
	switch result["status"] {
	case "failed":
		return 1
	case "unknown":
		return 2
	}
	return 0
}

func commandHelp(command string, out io.Writer) bool {
	switch command {
	case "prepare":
		fmt.Fprintln(out, "Usage: aivact --config FILE prepare RECIPE\n\nRead the configured source and save its baseline plus approved updates as a protected\ncontract. Run before the actor changes data. RECIPE is a name under recipes in FILE.\nReturns JSON with task_id; pass that identifier to verify. Business data is read-only.\nExit codes: 0 success; 2 unknown/error.")
	case "verify":
		fmt.Fprintln(out, "Usage: aivact --config FILE verify TASK_ID [--include-values]\n\nRead the source again and compare with an operator-prepared contract. TASK_ID is\nthe identifier returned by prepare. This does not execute or roll back the update.\n--include-values requests full evidence, which may expose sensitive record values.\nWithout the flag, evidence detail follows the operator configuration.\nReturns a JSON report with status passed, failed, or unknown and status_code 0, 1, or 2.\nExit codes: 0 passed; 1 failed; 2 unknown/error. Both failed and unknown block acceptance.")
	case "validate-config":
		fmt.Fprintln(out, "Usage: aivact --config FILE validate-config\n\nValidate configuration structure and semantics. This does not prove source\nconnectivity, credentials, permissions, or the correctness of a business change.\nReturns a JSON result. Exit codes: 0 valid; 2 unknown/error.")
	default:
		return false
	}
	return true
}
