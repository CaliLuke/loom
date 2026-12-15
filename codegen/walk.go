package codegen

import (
	"fmt"

	"github.com/CaliLuke/loom/expr"
)

// MappedAttributeWalker is the type of functions given to WalkMappedAttr. name
// is the name of the attribute, elem the name of the corresponding transport
// element (e.g. HTTP header). required is true if the attribute is required.
type MappedAttributeWalker func(name, elem string, required bool, a *expr.AttributeExpr) error

type attributeWalker struct {
	visit      func(*expr.AttributeExpr) error
	skipMapKey func(*expr.AttributeExpr) bool
	seen       map[string]bool
}

// Walk traverses the data structure recursively and calls the given function
// once on each attribute starting with a.
func Walk(a *expr.AttributeExpr, walker func(*expr.AttributeExpr) error) error {
	return attributeWalker{visit: walker, seen: make(map[string]bool)}.walk(a)
}

// WalkType traverses the data structure recursively and calls the given function
// once on each attribute starting with the user type attribute.
func WalkType(u expr.UserType, walker func(*expr.AttributeExpr) error) error {
	return attributeWalker{visit: walker, seen: map[string]bool{u.ID(): true}}.walk(u.Attribute())
}

// WalkMappedAttr iterates over the mapped attributes. It calls the given
// function giving each attribute as it iterates. WalkMappedAttr stops if there
// is no more attribute to iterate over or if the iterator function returns an
// error in which case it returns the error.
func WalkMappedAttr(ma *expr.MappedAttributeExpr, it MappedAttributeWalker) error {
	o := expr.AsObject(ma.Type)
	for _, nat := range *o {
		if err := it(nat.Name, ma.ElemName(nat.Name), ma.IsRequired(nat.Name), nat.Attribute); err != nil {
			return err
		}
	}
	return nil
}

// Recursive implementation of the Walk methods. Takes care of avoiding infinite
// recursions by keeping track of types that have already been walked.
func (w attributeWalker) walk(at *expr.AttributeExpr) error {
	if at == nil {
		return nil
	}
	if err := w.visit(at); err != nil {
		return err
	}
	walkUt := func(ut expr.UserType) error {
		if _, ok := w.seen[ut.ID()]; ok {
			return nil
		}
		w.seen[ut.ID()] = true
		return w.walk(ut.Attribute())
	}
	switch actual := at.Type.(type) {
	case nil, expr.Primitive:
		return nil
	case *expr.Array:
		return w.walk(actual.ElemType)
	case *expr.Map:
		if w.skipMapKey == nil || !w.skipMapKey(actual.KeyType) {
			if err := w.walk(actual.KeyType); err != nil {
				return err
			}
		}
		return w.walk(actual.ElemType)
	case *expr.Union:
		for _, nat := range actual.Values {
			if err := w.walk(nat.Attribute); err != nil {
				return err
			}
		}
	case *expr.Object:
		for _, cat := range *actual {
			if err := w.walk(cat.Attribute); err != nil {
				return err
			}
		}
		return w.walk(at.AdditionalAttributes)
	case *expr.ResultTypeExpr:
		return walkUt(actual.UserTypeExpr)
	case expr.UserType:
		return walkUt(actual)
	default:
		panic(NewError(nil, at, fmt.Errorf("unknown attribute type %T", actual)))
	}
	return nil
}
