package dbo4budgetus

// BudgetusSpaceDbo is the budgetus module entry for a Space, persisted at
// /spaces/{spaceID}/ext/budgetus.
//
// It carries no fields. The overrides sub-collection underneath it is read
// directly by members (Firestore rules grant a recursive read under
// /spaces/{spaceID}), so there is nothing to denormalize onto this document:
// a brief map here would be a second copy of a number that is money, and the
// two copies would eventually disagree. The type exists because the space
// module worker is generic over the module entry and needs something to
// instantiate.
//
// The document itself is never written by the override facades. Firestore does
// not require a parent document for a sub-collection to exist or to be read, so
// writing an empty one would only add a round trip.
type BudgetusSpaceDbo struct {
}

// Validate returns an error if the module entry is not valid. There are no
// fields to check, so it always succeeds.
func (v *BudgetusSpaceDbo) Validate() error {
	return nil
}
