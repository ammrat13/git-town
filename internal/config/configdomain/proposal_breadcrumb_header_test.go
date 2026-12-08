package configdomain_test

import (
	"testing"

	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/git-town/git-town/v24/internal/gohacks/stringss"
	. "github.com/git-town/git-town/v24/pkg/prelude"
	"github.com/shoenig/test/must"
)

func TestParseProposalBreadcrumbHeader(t *testing.T) {
	t.Parallel()
	tests := []struct {
		give stringss.Trimmed
		want Option[configdomain.ProposalBreadcrumbHeader]
	}{
		{give: "", want: None[configdomain.ProposalBreadcrumbHeader]()},
		{give: "stack header", want: Some(configdomain.ProposalBreadcrumbHeader("stack header"))},
	}
	for _, tt := range tests {
		have, err := configdomain.ParseProposalBreadcrumbHeader(tt.give, "test")
		must.NoError(t, err)
		must.True(t, have.Equal(tt.want))
	}
}
