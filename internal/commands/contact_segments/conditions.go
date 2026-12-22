package contact_segments

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/mailtrap/mailtrap-cli/internal/cmdutil"
	"github.com/spf13/cobra"
)

const conditionsUsage = `Conditions as a JSON array of condition groups, e.g. '[[{"name":"email","operator":"ends_with","value":"@example.com"}]]' (see the API docs for names, operators and values)`

const conditionsFileUsage = "Path to a JSON file with the conditions, as for --conditions"

func addConditionsFlags(cmd *cobra.Command, conditions, conditionsFile *string) {
	cmd.Flags().StringVar(conditions, "conditions", "", conditionsUsage)
	cmd.Flags().StringVar(conditionsFile, "conditions-file", "", conditionsFileUsage)
	cmd.MarkFlagsMutuallyExclusive("conditions", "conditions-file")
}

func conditionsChanged(cmd *cobra.Command) bool {
	return cmd.Flags().Changed("conditions") || cmd.Flags().Changed("conditions-file")
}

// parseConditions reads the conditions from --conditions or --conditions-file.
// Only the outer array is checked. The groups are sent as given: the API checks
// names, operators and values and answers with a 422 that says what is wrong.
func parseConditions(cmd *cobra.Command, conditions, conditionsFile string) ([]json.RawMessage, error) {
	if !cmd.Flags().Changed("conditions-file") {
		return cmdutil.ParseJSONArrayFlag[json.RawMessage]("conditions", conditions)
	}

	data, err := os.ReadFile(conditionsFile)
	if err != nil {
		return nil, fmt.Errorf("read file %s: %w", conditionsFile, err)
	}
	return cmdutil.ParseJSONArrayFlag[json.RawMessage]("conditions-file", string(data))
}
