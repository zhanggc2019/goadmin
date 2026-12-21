package cmd

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"

	"shadmin-cli/internal/mcpserver"
)

func init() {
	rootCmd.AddCommand(&cobra.Command{
		Use: "mcp", Short: "Serve read-only Shadmin tools over MCP stdio",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			// stdout belongs exclusively to the MCP transport.
			server := mcpserver.New(versionInfo.Version, loadConfig)
			return server.Run(cmd.Context(), &mcp.StdioTransport{})
		},
	})
}
