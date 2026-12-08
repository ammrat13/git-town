package configdomain

import (
	"github.com/git-town/git-town/v24/internal/gohacks/stringss"
	. "github.com/git-town/git-town/v24/pkg/prelude"
)

type ProposalBreadcrumbHeader string

func (self ProposalBreadcrumbHeader) String() string {
	return string(self)
}

func ParseProposalBreadcrumbHeader(value stringss.Trimmed, _ string) (Option[ProposalBreadcrumbHeader], error) {
	if value == "" {
		return None[ProposalBreadcrumbHeader](), nil
	}
	return Some(ProposalBreadcrumbHeader(value)), nil
}
