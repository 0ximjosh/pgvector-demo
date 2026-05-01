package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"pgvector-demo/db"
	"pgvector-demo/embeddings"
)

var searchCmd = &cobra.Command{
	Use:   "search [food description]",
	Short: "Find foods similar to a description using vector similarity",
	Args:  cobra.MinimumNArgs(1),
	RunE:  runSearch,
}

func runSearch(cmd *cobra.Command, args []string) error {
	query := strings.Join(args, " ")
	ctx := context.Background()

	pool, err := db.Connect(ctx)
	if err != nil {
		return fmt.Errorf("connecting to database: %w", err)
	}
	defer pool.Close()

	client := embeddings.NewClient()

	emb, err := client.Embed(ctx, query)
	if err != nil {
		return fmt.Errorf("embedding query: %w", err)
	}

	results, err := db.SearchFoods(ctx, pool, emb, 5)
	if err != nil {
		return fmt.Errorf("searching foods: %w", err)
	}

	if len(results) == 0 {
		fmt.Println("No results found. Run `demo init` first.")
		return nil
	}

	fmt.Printf("Query: %q\n\n", query)
	fmt.Printf("%-4s  %-35s  %-10s  %s\n", "Rank", "Name", "Similarity", "Description")
	fmt.Printf("%-4s  %-35s  %-10s  %s\n", "----", strings.Repeat("-", 35), "----------", strings.Repeat("-", 50))
	for i, r := range results {
		desc := r.Description
		if len(desc) > 50 {
			desc = desc[:47] + "..."
		}
		fmt.Printf("%-4d  %-35s  %-10.4f  %s\n", i+1, r.Name, r.Similarity, desc)
	}
	return nil
}
