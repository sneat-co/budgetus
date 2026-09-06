package const4budgetus

// OverridesCollection is the sub-collection of the budgetus module entry that
// holds per-space budget overrides:
//
//	/spaces/{spaceID}/ext/budgetus/overrides/{overrideID}
//
// One document per override, rather than a single map document keyed by line
// id, so a member editing one target never rewrites another member's edit that
// landed in the same second. Firestore security rules already grant space
// members a recursive read under /spaces/{spaceID}, so the frontend reads this
// collection directly and writes go over HTTP.
const OverridesCollection = "overrides"

const (
	EntriesCollection           = "entries"
	RevisionsCollection         = "revisions"
	OperationsCollection        = "operations"
	OverrideAuditCollection     = "overrideAudit"
	OverrideRevisionsCollection = "revisions"
)
