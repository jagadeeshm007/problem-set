package auth

import "errors"

var ErrUnknownRelation = errors.New("zanzibar: unknown object type or relation")

// Tuple "doc:roadmap#viewer@user:alice" = {Object: "doc:roadmap", Relation: "viewer", Subject: "user:alice"}.
// Subject may also be a userset: "group:eng#member" means "every member of group:eng".
type Tuple struct {
	Object, Relation, Subject string
}

// Rewrite defines who has a relation, as a UNION of:
//   - This: subjects written directly as tuples for this relation (users or usersets, followed recursively)
//   - Computed: other relations on the SAME object (e.g. every editor is a viewer)
//   - TupleToUserset: follow a relation to other objects, then check a relation THERE
//     (e.g. {Tupleset: "parent", Computed: "viewer"}: viewers of the doc's parent folder view the doc)
type Rewrite struct {
	This           bool
	Computed       []string
	TupleToUserset []TTU
}

type TTU struct{ Tupleset, Computed string }

// Schema: object type → relation → rewrite. Object type is the part before ':' ("doc" in "doc:roadmap").
type Schema map[string]map[string]Rewrite

type Store struct {
	// TODO
}

func NewStore(s Schema) *Store {
	// TODO: implement
	return &Store{}
}

func (s *Store) Write(ts ...Tuple) {
	// TODO: implement
}

// Check reports whether user (e.g. "user:alice") has relation on object. Unknown type/relation →
// ErrUnknownRelation. Group membership can be nested and even cyclic: Check must terminate (track visited
// (object, relation) pairs on the current path).
func (s *Store) Check(object, relation, user string) (bool, error) {
	// TODO: implement
	return false, nil
}
