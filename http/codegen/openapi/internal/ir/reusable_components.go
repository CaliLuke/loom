package ir

import (
	"fmt"
	"strings"

	"github.com/CaliLuke/loom/codegen"
)

const (
	ParameterComponentRefPrefix   = "#/components/parameters/"
	HeaderComponentRefPrefix      = "#/components/headers/"
	RequestBodyComponentRefPrefix = "#/components/requestBodies/"
	ResponseComponentRefPrefix    = "#/components/responses/"
	ExampleComponentRefPrefix     = "#/components/examples/"
)

type (
	exampleUsage struct {
		ref  *ExampleRef
		base string
	}

	headerUsage struct {
		ref  *HeaderRef
		base string
	}

	requestBodyUsage struct {
		ref  *RequestBodyRef
		base string
	}

	responseUsage struct {
		ref    *ResponseRef
		base   string
		status string
	}

	responseComponentUse struct {
		ref    *ResponseRef
		base   string
		status string
		keys   responseIdentity
		forced bool
	}

	responseHistoricalSlot struct {
		name     string
		semantic string
	}

	responseNameAllocator struct {
		authored         map[string]bool
		counts           map[string]int
		historical       map[string]responseHistoricalSlot
		reserved         map[string]bool
		historicalOwners map[string]string
		used             map[string]string
		bindings         map[responseIdentity]string
		canonical        map[string]string
		values           map[string]*Response
	}

	componentUsage[V any, R any] struct {
		ref    R
		base   string
		prefix string
	}
)

func componentizeDocument(doc *Document) error {
	if doc == nil {
		return nil
	}
	if doc.Components == nil {
		doc.Components = &Components{}
	}
	doc.Components.Examples = componentizeExamples(doc.Paths)
	headers, bodies, responses, err := authoredReusableComponents(doc.Paths)
	if err != nil {
		return err
	}
	doc.Components.Headers = mergeReusableComponents(headers, componentizeHeaders(doc.Paths, reservedReusableNames(headers)))
	doc.Components.RequestBodies = mergeReusableComponents(bodies, componentizeRequestBodies(doc.Paths, doc.Components.Schemas, reservedReusableNames(bodies)))
	doc.Components.Responses = mergeReusableComponents(responses, componentizeResponses(doc.Paths, doc.Components.Schemas, reservedReusableNames(responses)))
	doc.Components.Parameters = componentizeParameters(doc.Paths)
	return nil
}

func componentizeParameters(paths map[string]*PathItem) map[string]*ParameterRef {
	inlineRefs := collectInlineParameters(paths)
	if len(inlineRefs) == 0 {
		return nil
	}

	counts := make(map[string]int)
	for _, ref := range inlineRefs {
		hash, err := hashReusableValue(ref.Value)
		if err != nil || hash == "" {
			continue
		}
		counts[hash]++
	}

	components := make(map[string]*ParameterRef)
	namesByHash := make(map[string]string)
	hashesByName := make(map[string]string)
	for _, ref := range inlineRefs {
		if ref == nil || ref.Value == nil || ref.Ref != "" {
			continue
		}
		hash, err := hashReusableValue(ref.Value)
		if err != nil || (!shouldForceComponentizeParameter(ref.Value) && counts[hash] < 2) {
			continue
		}
		name, ok := namesByHash[hash]
		if !ok {
			name = uniqueParameterComponentName(ref.Value, hash, hashesByName)
			namesByHash[hash] = name
			hashesByName[name] = hash
			components[name] = &ParameterRef{Value: ref.Value}
		}
		ref.Ref = ParameterComponentRefPrefix + name
		ref.Value = nil
	}
	if len(components) == 0 {
		return nil
	}
	return components
}

func componentizeExamples(paths map[string]*PathItem) map[string]*ExampleRef {
	usages := collectExampleUsages(paths)
	return componentizeReusableRefs(
		usages,
		func(usage exampleUsage) componentUsage[Example, *ExampleRef] {
			return componentUsage[Example, *ExampleRef]{ref: usage.ref, base: usage.base, prefix: ExampleComponentRefPrefix}
		},
		func(ref *ExampleRef) *Example {
			if ref == nil {
				return nil
			}
			return ref.Value
		},
		func(ref *ExampleRef, path string) {
			ref.Ref = path
			ref.Value = nil
		},
		func(value *Example) *ExampleRef { return &ExampleRef{Value: value} },
		func(usage componentUsage[Example, *ExampleRef]) bool {
			example := valueOfExampleRef(usage.ref)
			return example != nil && strings.TrimSpace(example.ComponentName) != ""
		},
		nil,
	)
}

func componentizeHeaders(paths map[string]*PathItem, reserved map[string]bool) map[string]*HeaderRef {
	usages := collectHeaderUsages(paths)
	return componentizeReusableRefs(
		usages,
		func(usage headerUsage) componentUsage[Header, *HeaderRef] {
			return componentUsage[Header, *HeaderRef]{ref: usage.ref, base: usage.base, prefix: HeaderComponentRefPrefix}
		},
		func(ref *HeaderRef) *Header {
			if ref == nil {
				return nil
			}
			return ref.Value
		},
		func(ref *HeaderRef, path string) {
			ref.Ref = path
			ref.Value = nil
		},
		func(value *Header) *HeaderRef { return &HeaderRef{Value: value} },
		func(componentUsage[Header, *HeaderRef]) bool { return false },
		reserved,
	)
}

func componentizeRequestBodies(paths map[string]*PathItem, schemas map[string]*Schema, reserved map[string]bool) map[string]*RequestBodyRef {
	usages := collectRequestBodyUsages(paths)
	return componentizeReusableRefs(
		usages,
		func(usage requestBodyUsage) componentUsage[RequestBody, *RequestBodyRef] {
			return componentUsage[RequestBody, *RequestBodyRef]{
				ref:    usage.ref,
				base:   requestBodyComponentBase(usage, schemas),
				prefix: RequestBodyComponentRefPrefix,
			}
		},
		func(ref *RequestBodyRef) *RequestBody {
			if ref == nil {
				return nil
			}
			return ref.Value
		},
		func(ref *RequestBodyRef, path string) {
			ref.Ref = path
			ref.Value = nil
		},
		func(value *RequestBody) *RequestBodyRef { return &RequestBodyRef{Value: value} },
		func(usage componentUsage[RequestBody, *RequestBodyRef]) bool {
			return shouldForceComponentizeRequestBody(requestBodyValue(usage.ref))
		},
		reserved,
	)
}

func componentizeResponses(paths map[string]*PathItem, schemas map[string]*Schema, reserved map[string]bool) map[string]*ResponseRef {
	uses := collectResponseComponentUses(paths, schemas)
	allocator := newResponseNameAllocator(uses, reserved)
	components := make(map[string]*ResponseRef)
	for _, use := range uses {
		if !use.forced && allocator.counts[use.keys.semantic] < 2 {
			continue
		}
		name := allocator.name(use)
		if components[name] == nil {
			value := *allocator.values[name]
			if !value.OmitDescription {
				value.Description = responseComponentDescription(use.status)
			}
			components[name] = &ResponseRef{Value: &value}
		}
		if !use.ref.Value.OmitDescription && use.ref.Value.Description != components[name].Value.Description {
			description := use.ref.Value.Description
			use.ref.Description = &description
		}
		use.ref.Ref = ResponseComponentRefPrefix + name
		use.ref.Value = nil
	}
	if len(components) == 0 {
		return nil
	}
	return components
}

func collectResponseComponentUses(paths map[string]*PathItem, schemas map[string]*Schema) []responseComponentUse {
	usages := collectResponseUsages(paths)
	uses := make([]responseComponentUse, 0, len(usages))
	for _, usage := range usages {
		if usage.ref == nil || usage.ref.Value == nil || usage.ref.Ref != "" {
			continue
		}
		keys, err := responseKeys(usage.ref, usage.status, schemas)
		if err != nil || keys.semantic == "" || keys.allocation == "" {
			continue
		}
		base := usage.base
		if inferred := reusableResponseComponentBase(usage.ref, usage.status, schemas); inferred != "" {
			base = inferred
		}
		uses = append(uses, responseComponentUse{
			ref: usage.ref, base: base, status: usage.status, keys: keys,
			forced: shouldForceComponentizeResponse(usage.ref.Value),
		})
	}
	return uses
}

func newResponseNameAllocator(uses []responseComponentUse, reserved map[string]bool) *responseNameAllocator {
	a := &responseNameAllocator{
		authored:         reserved,
		counts:           make(map[string]int),
		historical:       make(map[string]responseHistoricalSlot),
		reserved:         make(map[string]bool),
		historicalOwners: make(map[string]string),
		used:             make(map[string]string),
		bindings:         make(map[responseIdentity]string),
		canonical:        make(map[string]string),
		values:           make(map[string]*Response),
	}
	for _, use := range uses {
		a.counts[use.keys.semantic]++
		if use.forced {
			a.reserved[use.base] = true
		}
	}
	for name := range reserved {
		a.reserved[name] = true
	}
	a.reserveHistorical(uses)
	return a
}

func collectInlineParameters(paths map[string]*PathItem) []*ParameterRef {
	refs := make([]*ParameterRef, 0)
	for _, path := range orderedPathKeys(paths) {
		pathItem := paths[path]
		if pathItem == nil {
			continue
		}
		for _, op := range orderedOperations(pathItem) {
			refs = appendInlineParameterRefs(refs, op.Parameters)
		}
	}
	return refs
}

func appendInlineParameterRefs(dst []*ParameterRef, refs []*ParameterRef) []*ParameterRef {
	for _, ref := range refs {
		if ref == nil || ref.Value == nil || ref.Ref != "" {
			continue
		}
		dst = append(dst, ref)
	}
	return dst
}

func collectExampleUsages(paths map[string]*PathItem) []exampleUsage {
	usages := make([]exampleUsage, 0)
	for _, path := range orderedPathKeys(paths) {
		pathItem := paths[path]
		if pathItem == nil {
			continue
		}
		for _, operation := range orderedOperations(pathItem) {
			usages = append(usages, operationExampleUsages(operation)...)
		}
	}
	return compactExampleUsages(usages)
}

func operationExampleUsages(operation *Operation) []exampleUsage {
	if operation == nil {
		return nil
	}
	usages := make([]exampleUsage, 0)
	opName := componentNameFromOperation(operation.OperationID)
	for _, parameter := range operation.Parameters {
		usages = append(usages, parameterExampleUsages(parameter, opName+"Parameter")...)
	}
	if operation.RequestBody != nil && operation.RequestBody.Value != nil {
		for _, contentType := range orderedStringKeys(operation.RequestBody.Value.Content) {
			mediaType := operation.RequestBody.Value.Content[contentType]
			base := opName + mediaTypeComponentSuffix(contentType) + "RequestBody"
			usages = append(usages, mediaTypeExampleUsages(mediaType, base)...)
		}
	}
	for _, status := range orderedStringKeys(operation.Responses) {
		response := operation.Responses[status]
		if response == nil || response.Value == nil {
			continue
		}
		base := opName + responseStatusComponentSuffix(status) + "Response"
		for _, headerName := range orderedStringKeys(response.Value.Headers) {
			header := response.Value.Headers[headerName]
			usages = append(usages, headerExampleUsages(header, headerComponentBase(headerName))...)
		}
		for _, contentType := range orderedStringKeys(response.Value.Content) {
			mediaType := response.Value.Content[contentType]
			usages = append(usages, mediaTypeExampleUsages(mediaType, base+mediaTypeComponentSuffix(contentType))...)
		}
	}
	return usages
}

func parameterExampleUsages(ref *ParameterRef, prefix string) []exampleUsage {
	if ref == nil || ref.Value == nil {
		return nil
	}
	base := prefix + codegen.Goify(parameterComponentSuffix(ref.Value.Name), true)
	return namedExampleUsages(ref.Value.Examples, base)
}

func mediaTypeExampleUsages(mediaType *MediaType, base string) []exampleUsage {
	if mediaType == nil {
		return nil
	}
	return namedExampleUsages(mediaType.Examples, base)
}

func headerExampleUsages(ref *HeaderRef, base string) []exampleUsage {
	if ref == nil || ref.Value == nil {
		return nil
	}
	return namedExampleUsages(ref.Value.Examples, base)
}

func namedExampleUsages(examples map[string]*ExampleRef, base string) []exampleUsage {
	if len(examples) == 0 {
		return nil
	}
	usages := make([]exampleUsage, 0, len(examples))
	for _, name := range orderedStringKeys(examples) {
		ref := examples[name]
		if ref == nil || ref.Value == nil || ref.Ref != "" {
			continue
		}
		usages = append(usages, exampleUsage{
			ref:  ref,
			base: base + codegen.Goify(name, true) + "Example",
		})
	}
	return usages
}

func compactExampleUsages(usages []exampleUsage) []exampleUsage {
	if len(usages) == 0 {
		return nil
	}
	seen := make(map[*ExampleRef]struct{}, len(usages))
	compacted := make([]exampleUsage, 0, len(usages))
	for _, usage := range usages {
		if usage.ref == nil {
			continue
		}
		if _, ok := seen[usage.ref]; ok {
			continue
		}
		seen[usage.ref] = struct{}{}
		compacted = append(compacted, usage)
	}
	return compacted
}

func collectHeaderUsages(paths map[string]*PathItem) []headerUsage {
	usages := make([]headerUsage, 0)
	for _, path := range orderedPathKeys(paths) {
		pathItem := paths[path]
		if pathItem == nil {
			continue
		}
		for _, operation := range orderedOperations(pathItem) {
			for _, status := range orderedStringKeys(operation.Responses) {
				response := operation.Responses[status]
				if response == nil || response.Value == nil {
					continue
				}
				for _, headerName := range orderedStringKeys(response.Value.Headers) {
					ref := response.Value.Headers[headerName]
					if ref == nil || ref.Value == nil || ref.Ref != "" {
						continue
					}
					usages = append(usages, headerUsage{ref: ref, base: headerComponentBase(headerName)})
				}
			}
		}
	}
	return usages
}

func collectRequestBodyUsages(paths map[string]*PathItem) []requestBodyUsage {
	usages := make([]requestBodyUsage, 0)
	for _, path := range orderedPathKeys(paths) {
		pathItem := paths[path]
		if pathItem == nil {
			continue
		}
		for _, operation := range orderedOperations(pathItem) {
			if operation.RequestBody == nil || operation.RequestBody.Value == nil || operation.RequestBody.Ref != "" {
				continue
			}
			usages = append(usages, requestBodyUsage{
				ref:  operation.RequestBody,
				base: componentNameFromOperation(operation.OperationID) + "RequestBody",
			})
		}
	}
	return usages
}

func collectResponseUsages(paths map[string]*PathItem) []responseUsage {
	usages := make([]responseUsage, 0)
	for _, path := range orderedPathKeys(paths) {
		pathItem := paths[path]
		if pathItem == nil {
			continue
		}
		for _, operation := range orderedOperations(pathItem) {
			for _, status := range orderedStringKeys(operation.Responses) {
				ref := operation.Responses[status]
				if ref == nil || ref.Value == nil || ref.Ref != "" {
					continue
				}
				usages = append(usages, responseUsage{
					ref:    ref,
					base:   responseComponentBase(operation.OperationID, status),
					status: status,
				})
			}
		}
	}
	return usages
}

// reserveHistorical reproduces the complete parent pass before semantic
// eligibility filtering. Even an old class split into ineligible singletons
// owns a reserved public slot. Slot values retain their exact original producer.
func (a *responseNameAllocator) reserveHistorical(uses []responseComponentUse) {
	counts := make(map[string]int)
	for _, use := range uses {
		counts[use.keys.allocation]++
	}
	hashesByName := make(map[string]string)
	for name := range a.authored {
		hashesByName[name] = "reserved"
	}
	for _, use := range uses {
		if !use.forced && counts[use.keys.allocation] < 2 {
			continue
		}
		if _, exists := a.historical[use.keys.allocation]; exists {
			continue
		}
		name := uniqueReusableComponentName(use.base, use.keys.allocation, hashesByName)
		hashesByName[name] = use.keys.allocation
		a.historical[use.keys.allocation] = responseHistoricalSlot{
			name: name, semantic: use.keys.semantic,
		}
		a.reserved[name] = true
		if _, claimed := a.historicalOwners[name]; claimed {
			continue
		}
		a.historicalOwners[name] = use.keys.semantic
		if use.forced || a.counts[use.keys.semantic] >= 2 {
			if a.canonical[use.keys.semantic] == "" {
				a.canonical[use.keys.semantic] = name
			}
			a.values[name] = use.ref.Value
		}
	}
}

func (a *responseNameAllocator) name(use responseComponentUse) string {
	if name := a.bindings[use.keys]; name != "" {
		return name
	}
	slot, hadSlot := a.historical[use.keys.allocation]
	name := ""
	if hadSlot && slot.semantic == use.keys.semantic && a.historicalOwners[slot.name] == use.keys.semantic {
		name = slot.name
	} else if !hadSlot {
		name = a.canonical[use.keys.semantic]
	}
	if name == "" {
		name = a.fallback(use)
	}
	a.used[name] = use.keys.semantic
	a.bindings[use.keys] = name
	if a.canonical[use.keys.semantic] == "" {
		a.canonical[use.keys.semantic] = name
	}
	if _, exists := a.values[name]; !exists {
		a.values[name] = use.ref.Value
	}
	return name
}

func (a *responseNameAllocator) fallback(use responseComponentUse) string {
	// Prefix extension and then a numeric suffix resolve occupied names without
	// taking any historical or authored slot, including slots allocated later.
	for width := 8; width <= len(use.keys.semantic); width += 8 {
		name := use.base + "_" + use.keys.semantic[:width]
		if !a.reserved[name] && a.used[name] == "" {
			return name
		}
	}
	base := use.base + "_" + use.keys.semantic
	for suffix := 2; ; suffix++ {
		name := fmt.Sprintf("%s_%d", base, suffix)
		if !a.reserved[name] && a.used[name] == "" {
			return name
		}
	}
}
