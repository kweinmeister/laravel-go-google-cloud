package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTicketsTable(ctx context.Context) error {
	return schema.Create(ctx, "tickets", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("subject")
		table.Text("body")
		table.String("status").Default("pending")
		table.String("priority").Nullable()
		table.String("category").Nullable()
		table.Text("summary").Nullable()
		table.Timestamps()

		table.Index("user_id", "status")
	})
}
