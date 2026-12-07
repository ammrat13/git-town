package proposallineage

import (
	"github.com/git-town/git-town/v24/internal/config/configdomain"
	"github.com/git-town/git-town/v24/internal/forge/forgedomain"
	"github.com/git-town/git-town/v24/internal/git/gitdomain"
	. "github.com/git-town/git-town/v24/pkg/prelude"
)

type RenderSectionArgs struct {
	Connector     Option[forgedomain.Connector]
	CurrentBranch gitdomain.LocalBranchName
	DisplayArgs   RenderSectionDisplayArgs
	ForgeType     Option[forgedomain.DetectedForgeType]
	Lineage       configdomain.Lineage
}

type RenderSectionDisplayArgs struct {
	Breadcrumb configdomain.ProposalBreadcrumb
	Direction  configdomain.ProposalBreadcrumbDirection
	Order      configdomain.Order
}

// RenderSection provides the branch lineage for the given branch in Markdown format, ready to be embedded into a proposal body.
func RenderSection(args RenderSectionArgs) string {
	// step 1: calculate the lineage tree for the given branch
	tree := CalculateTree(args.CurrentBranch, args.Lineage, args.DisplayArgs.Order)

	if !args.DisplayArgs.Breadcrumb.DisplayBreadcrumb(tree.BranchCount()) {
		return ""
	}

	// step 2: add proposals to the tree
	treeWithProposals := AddProposalsToTree(tree, args.Connector)

	// step 3: render the tree into Markdown format
	return RenderTree(RenderTreeArgs{
		Connector:     args.Connector,
		CurrentBranch: args.CurrentBranch,
		DisplayArgs: RenderTreeDisplayArgs{
			Direction: args.DisplayArgs.Direction,
		},
		ForgeType: args.ForgeType,
		Tree:      treeWithProposals,
	})
}
