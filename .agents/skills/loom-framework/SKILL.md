---
name: loom-framework
description: Develop and maintain the Loom framework repository itself. Use for changes to DSL implementation, expr, codegen, HTTP/gRPC/JSON-RPC transports, OpenAPI generation, framework runtime packages, fixtures, internal architecture, or contributor workflows. Do not use for ordinary application-level Loom adoption.
---

# Maintain the Loom Framework

Use this skill for work inside the Loom framework repository: implementing or
reviewing DSL behavior, expression evaluation, generators, transport runtimes,
OpenAPI output, framework tests, fixtures, and contributor tooling.

Do not use this skill for ordinary consumer work in `design/`, `gen/`, service
implementations, or application bootstrap. Use the `loom` skill for those
tasks. This skill also owns the stronger delivery workflow for new framework
capabilities; there is no separate capability-maintenance skill.

## Start Here

1. Read the repository `AGENTS.md` completely.
2. Identify the owning layer before editing:
   - `dsl/` for public authoring functions
   - `expr/` for evaluated design semantics and validation
   - `codegen/` for shared generated Go models
   - `http/`, `grpc/`, or `jsonrpc/` for transport-specific behavior
   - `http/codegen/openapi/internal/ir` for OpenAPI analysis and contract
     decisions
   - `http/codegen/openapi/v3` for versioned OpenAPI rendering
   - `vet/` for evaluated-design and consuming-module adoption diagnostics
3. Inspect nearby direct tests and meaningful fixtures.
4. Read the relevant public guide and the consumer `loom` skill only when the
   task changes how users design or operate a Loom service.
5. Find the owning proof or model in the [formal model index](references/formal-models.md).
   Read its assumptions, implementation correspondence and expected failures
   before changing the behavior it describes.

Fix the root framework boundary. Do not patch generated `gen/` output or add an
application-facing workaround when the framework owns the behavior.

## Adding or Changing Framework Capabilities

Apply this section when adding public DSL surface, generator or transport
behavior, OpenAPI or JSON Schema features, auth/session semantics, request or
response decoding, or another framework behavior intended to remove
application glue.

Before implementing, identify:

1. the repeated application workaround or concrete risk
2. the generic framework behavior that should replace it
3. a real consuming application or contract that proves the need
4. the framework layer that owns the behavior
5. what policy must remain application-owned

If those boundaries are unclear, do not add framework surface yet. Prefer the
narrowest behavior that removes the actual workaround, and do not special-case
one application's protocol flow when a generic transport or contract behavior
is the real fix.

A capability is complete only when:

- implementation lives at the correct ownership layer
- direct, generated-output, regression, and broader transport tests cover the
  relevant behavior
- coverage includes normal, edge, invalid, ambiguous, and still-rejected cases
  where applicable
- public docs and the consumer `loom` skill describe changed application usage
- internal architecture or workflow changes are recorded in this skill
- any live roadmap item reflects the delivered state
- the change is committed and pushed unless the user asks otherwise

For decoding capabilities, cover successful decoding, invalid input,
validation after decoding, and removal of the old custom workaround. For
contract output, pair structural assertions with rendered output and parser or
consumer validation.

## Architecture Boundaries

- Nullable errors have a shared service-level nominal owner distinct from the
  authored payload. Error descriptors retain both representations and a checked
  constructor. HTTP and JSON-RPC consume that owner; generic Nullable remains
  data, and gRPC admission stays unchanged. ErrorName agreement belongs to the
  generated owner's checked Payload operation. JSON-RPC candidate arbitration
  preserves absent/null/concrete data and requires exactly one match. Keep the
  nullable_error_owner model and actual generated error round trips aligned.
- `internal/representation.ConcreteAttribute` owns root carrier extraction while
  retaining child/layout/default facts. HTTP nullable response projection uses it
  for selected body and metadata field storage, with checked source preparation
  before publication and checked reconstruction through existing transforms.
  Selected members need concrete parents and supplied child storage. Metadata-only
  mappings reconstruct concrete parents; truly bodyless mappings retain absence.
  Shared source presence captures actual native/view layout before conversions;
  tag matching remains independent of subsequent projection validity. Whole null
  plus supplied metadata is a contradiction. Wire presence, not defaulted decoded values, determines supplied
  metadata. Keep the nullable response_projection model and generated ordinary
  result/error controls aligned.

- `encodingmeta.StructTags`, `FormFieldName` and `FormTagName` own full-tag
  replacement and form omission. `expr.HTTPFormBodyEncoding` and
  `expr.HTTPMultipartBodyEncoding` capture recursive root alternatives, effective
  names, omission, codecs and physical key claims. Transport IR, generation,
  representation plans and OpenAPI consume those contracts. Codegen's private
  `bodyCarrierPlan` projects captured JSON/native storage roles for naming and
  layout; it does not resolve codecs again or infer them from MIME labels. Authored encoding metadata uses element names; export remaps
  a detached metadata copy to wire names. Form names stay at the form root;
  nested JSON fields keep their own tags. Keep the
  [form-tag model](../../../internal/encodingmeta/tla/form_tags/README.md) aligned.
- `expr.HTTPBodyProjection` owns the authored source and the excluded members
  of a flattened HTTP body. `projectHTTPBody` and `removeAttribute` are its only
  writers; explicit Body clones record their own source. OpenAPI derives body
  composition, hint binding and child publication from that record. Contributors
  come from `expr.ProjectHTTPBodyContributor` and `representation.ProjectContributor`,
  which reuse the shared normalization with the body's captured contract rebound
  by authored field identity. Do not restore original bases, slice contributors
  from the child body, or copy raw encoding metadata. Keep the
  [HTTP body projection model](../../../expr/tla/http_body_projection/README.md) aligned.
  Form field generation consumes captured codecs for ordinary and styled
  properties. Keep null admission separate from structural shape and pass it
  explicitly to JSON field decoding. Outgoing field presence follows the
  physical carrier, including native union Kind. Media branch field contexts
  apply their own recorded layout before projection; never inherit parent
  JSON-union presence into a native form branch. Keep the JSON field-policy
  model under `http/tla/json_field_policy` aligned with runtime and generated
  required/optional-field controls.
  `renderFormRootRequestDecode` owns body presence for ordinary, map and union
  form requests. It uses `ParseRawFormWithLimit` and captured raw-input presence,
  never decoded key count. Required forms decode even a zero-byte empty value
  set; optional forms skip decoding only when raw input is empty. Preserve
  selected-object nil absence, field validation and body-limit errors. Keep the
  untagged-presence model and maintained ordinary-form generated controls aligned.

- OpenAPI component acquisition uses ordered structural fingerprint registrations;
  contributor preparation keys route to selected handles, not another identity
  policy. Visiting handles stay outside completed schemas. Suffixed canonical
  claims retain the actual prepared target/example-node binding; canonical
  metadata alone does not authorize reuse between occurrences. Bind contributor
  roots before traversal and retain their final reference-local result cells and
  walk-stable discriminator records. One held scope plans from complete logical
  edges, installs mapping slots, materializes projections, then compares live
  canonical bodies. Root and nested projection use the same owner. Keep the
  [projected acquisition models](../../../http/codegen/openapi/internal/ir/tla/projected_acquisition/README.md)
  and canonical, nullable, annotation and parameter-order regressions aligned.
  Outer-scope registration rollback uses a changed-entry journal, not full map
  snapshots. Route index writes/deletes/lazy allocation through its owner;
  detach changed reference buckets before element updates and scoped appends,
  including spare capacity that could retain rolled-back bindings. Nested completion
  shares the journal, and success/error/panic releases it. Keep the
  [journal model](../../../http/codegen/openapi/internal/ir/tla/acquisition_journal/README.md)
  and rollback/scaling controls aligned.

- Distinct HTTP media mappings belong to endpoint/response occurrences, not to
  reusable service unions. Transport IR retains each branch's schema, examples,
  codec and field encoding. Form roots have independent native-presence carriers;
  nested JSON fields retain JSON carriers in both directions, including outgoing
  decoder replay. Alias flattening preserves occurrence-first HTTP media metadata
  before discarding the alias, including imported source type facts. Copying a
  union body rebinds every media variant to its branch in the copied graph.
  Conversion contexts must honor both true and false recorded presence policies. Incoming matching and outgoing
  consistency share `internal/httpcodec`; select factories before response status.
  Keep the media-selection and physical-layout models and generated exchange
  specimen aligned.

- Function-form HTTP body templates retain a source occurrence and a detached
  authored property layer. Callbacks run once at normal DSL time, including
  `CollectionOf` registration. The expression composer publishes completed
  effective fields before transport preparation. Do not defer callbacks, infer
  authorship from value equality, or replace selected bodies with whole source
  graphs. Capture ends before framework writes; value snapshots discard capture
  state. Keep the [body-template model](../../../expr/tla/body_template/README.md)
  and nested/copy/generated regressions aligned. Expression publication does not
  replace transport default-admission or conversion rules.

- DSL localization completes both `Type` and `ResultType` declarations before
  copying their fields and views. The shared evaluation registry runs each
  callback once in its native DSL context; running declarations retain the
  existing deferred-reference ownership. Keep the
  [localization model](../../../dsl/tla/type_localization/README.md), direct
  declaration-order tests and localized-result generated specimen aligned.

- `expr.DupAtt` retains source-node identity within a detached graph: distinct
  nodes may share a nominal ID, while repeated edges and cycles share their copy.
  Mutating body traversals (`walkUserTypes`, HTTP alias lowering and transport IR
  normalization) visit by source reference and register before mutation. Every
  physical copy needs suffixing and service-package removal; generated naming
  registries keep their separate declaration identity. Keep the
  [source-copy and traversal models](../../../expr/tla/type_copy/README.md) and
  compiled custom-package/default transport controls aligned.

- `admission.Rate` serializes the maintained token bucket's Allow and complete
  rate/burst policy updates. Preserve accrued allowance, clamp on reductions and
  never reset quota on reconfiguration. `RateAdmission` owns bounded cooperative
  backend checks and safe failures; HTTP and protected endpoint adapters retain
  their respective placement and authored error contracts. `KeyedRate` owns
  bounded local per-key buckets under one mutex: it evicts only buckets refilled
  to the full burst (recreation is then accounting-neutral) and denies new keys
  at capacity with the delay until the first bucket is full. A min-heap ordered
  by each bucket's full time keeps Allow at O(log maxKeys) under key churn;
  eviction examines only due buckets and reschedules one that rounding left
  just short of full. Policy updates recompute every full time. Keep the churn
  work-bound test. HTTP `RateLimit` owns rejection status, Retry-After and
  Content-Length removal; a `RateLimitResponder` renders only headers and body. Grouping, distributed
  policy and retries remain application-owned. Keep the rate model, fractional
  accounting tests, keyed eviction tests and generated example aligned.

- `admission.Concurrency` owns local unary permits, live capacity updates and
  coherent counters under one mutex. Endpoint exit releases the permit;
  cancellation and resizing never do. Existing protected endpoint composition
  owns validation/access ordering, and authored errors own transport mappings.
  Keep the bounded model under `admission/tla/concurrency` and the runnable
  generated example aligned. Streaming lifetime, distributed admission,
  adaptive policy, configuration endpoints and metrics backends remain outside
  this helper.

- Reusable OpenAPI body, response, and header references share one typed importer
  walk. Resolve onto occurrence copies before planning; keep component identity
  and annotation edges separate from baseline values. The IR allocates authored
  identities before inferred components and reserves their names. Versioned
  serializers preserve absent versus explicitly empty reference annotations.
  Keep the reusable-reference model and cross-kind round-trip tests aligned.
  Schema boolean annotation emission and DSL block selection share
  `Schema.hasBooleanAnnotation`: authored false remains local metadata, while
  absence does not override a contributor. Keep the importer annotation-presence
  model and compiled native declaration ownership tests aligned.


- `expr.AttributeExpr.ObjectOpenness` is the only reader of authored object
  openness; `CloseObject` and body copies are its only writers. Value admission,
  examples, value plans, untagged validation, representation and the OpenAPI
  analyzer and hash consume it; `scripts/lint_object_openness.sh` rejects other
  uses of the metadata key. Unset objects close under API closed-objects mode;
  explicit open objects do not. A base's effective policy follows aliases.
  `Extend` applies a closed base to its own members: every closed base must
  declare each composed wire key, and the derived type inherits the closure.
  A named-type occurrence's own policy is resolved where its representation
  is chosen, after finalization: the OpenAPI analyzer merges it through
  `componentAttribute` into a variant component (never an overlay annotation)
  and hashes it into the parent, and unionjson projects a per-type, per-policy
  copy of its private target. Do not copy types for it during composition;
  copies there miss later constraint and result-type finalization. Policy
  belongs on object schemas, never beside a `$ref`. Keep the object openness
  model aligned. Selected result views copy declaration openness through
  `CopyObjectOpenness`, preserving unset versus explicit open under API defaults.
  Keep the projection model and root/nested/collection rendered controls aligned.
  Example shape admission and value resolution consult effective named-chain
  openness at the original occurrence. `valueExampleShapeQuery` retains that
  owner while walking aliases; it reports undeclared members separately from
  legacy partial-shape compatibility and map-key collisions, and defers opaque
  codecs. Root validation checks declaration-owned examples even when unused.
  Root declaration validation also checks each type's own metadata once, including
  unused types. `validateMetadata` is shared with occurrence validation; it must
  not revalidate a referenced declaration or mark runtime children as visited.
  Result declarations validate their own selected view through the result owner;
  references validate views on the referenced result type. OpenAPI view selection
  honors its existing projected-result marker before falling back to declaration
  metadata, so an applied view is not recursively selected again. Collection presence
  remains occurrence-scoped. Keep named-admission and
  declaration-metadata models and declaration/occurrence/union controls aligned.

- Typed objects (`AttributeExpr.AdditionalAttributes`, `ObjectTyped`) keep
  semantic declarations separate from physical members. `PhysicalMembers`,
  `AdditionalMembersCarrier` and `ObjectFields` facts (`CaseStrict`) are the
  owners of declared struct fields and the additional map;
  `RequiredAdditionalMembers` owns literal undeclared required keys, which stay
  in that map. Requiredness checks key membership, independent of value. Mapped
  attributes and effective constraints must preserve those literal keys;
  struct emitters, transforms, validation, defaults and value resolution
  consume them. Composition applies each typed base to the members it does not
  declare and conjoins policies: unvalidated `Any` is neutral, disjoint JSON
  kinds and contradictory validations close the object (decided during the
  walk, before dependants copy the policy), and overlapping non-refining types
  are rejected. Transport projections record removed members as
  `OmittedMembers`; they are neither required nor admitted as extras, and
  `PhysicalWireNames` includes them. Outbound conversions fail on extras that
  collide with physical wire names (`loom.CheckAdditionalMembers`). Type
  walkers that collect, rename or hash types must visit
  `AdditionalAttributes`. The importer translates typed reference siblings by
  redeclaring base-only properties. Keep the additional attributes models
  aligned.

- Captured value plans retain typed additional-member edges through schema
  identity, baseline positions, examples, observation, projection, decoding and
  JSONShape lowering. HTTP policy traversal and target copies visit the same
  edges with occurrence-specific contexts. Extra-key presence is explicit;
  an empty key is never a missing-value sentinel. Keep the
  [additional projection model](../../../expr/tla/additional_projection/README.md)
  aligned; do not repair byte schemas separately from value projection.

- OpenAPI object requirements and their fingerprints consume shared requiredness
  with retained physical members and typed additional keys after projection. Detached composition copies may retain only
  local Validation; named reference overlays keep those local requirements. Usage
  pruning retains removed declared keys separately from forbidden wire names. Keep
  `http/codegen/openapi/internal/ir/tla/required_projection` and the nested
  composition/multipart contract regressions aligned.

- `Required` belongs to its authored occurrence. DSL evaluation and deferred
  reference completion must not write local requirements into a shared named
  declaration. Method customization explicitly owns a new declaration and
  materializes requirements there. Mapped projections retain immutable
  declaration field facts; storage uses `LayoutRequired`, while validation
  conjoins semantic requirements in the physical declaration's context. Keep
  required additional-key membership on the occurrence as well. The
  [required occurrence model](../../../dsl/tla/required_occurrence/README.md)
  records rejected write-through and deferred-copy policies and their tests.

- OpenAPI import normalizes reference assertions with the target's carrier
  context, retaining separate reference identity and local constraints. Persist
  rejected intersections for planner and renderer admission. Normalize effective
  target nullability through membership before supplying carrier context.
  Object overlays use Extend; CompositionBases retains declaration identity for
  the OpenAPI allOf reference marker, while the composed shape owns physical
  fields. Preserve closed-object key sets and do not remove inherited nullability.
  Object field facts
  distinguish semantic Required from LayoutRequired on the physical declaration;
  named occurrence requirements validate the existing carrier. Keep the
  reference-sibling model and generated required-field regression aligned.

- `expr.IsNullable` supplies effective nullability to prepared JSON schema
  matching and lowered `JSONShape` descriptions. Nullable null bypasses value
  predicates, including enums, while ordinary Any null still obeys its enum.
  Inline JSON Schema and OpenAPI lift named occurrence refinements inside the
  nullable value domain. Runtime descriptors validate before matching; null
  never hides malformed descriptions or changes untagged union uniqueness.
  Keep the nullable-enum model beside `pkg/tla/untagged_json` and schema/codec
  agreement tests aligned.

- Shared `recurseValidationCode` guards optional native array/map occurrences
  before their predicates. Nil is absence only there; required roots, elements
  and extracted Optional/Nullable values retain their concrete-value validation.
  `AttributeContext.CollectionNilIsEmpty` records protobuf's nil-as-empty
  storage independently of scalar pointers; context copies retain it so wrapped
  and streamed collection predicates still run. Keep named occurrence guards and
  the collection-presence model under
  `codegen/tla/validation_carrier` aligned; do not patch individual transports.

- `execution/` owns typed activity/workflow contracts, activity options and
  futures. `execution/adapter` owns handler reflection, not serialization.
  `execution/selvedge` owns private producer/worker handles, one lifecycle gate,
  frozen admission identity and identity-first lookup. Worker Activities take
  the lifecycle gate before their registry lock, even through retained handles.
  Cleanup drains admitted operations and retries native shutdown only for
  `ErrShutdownInterrupted`; unmarked results, including context-wrapping errors,
  are final. Roles cannot restart. Selvedge owns persistence, dispatch, leases,
  retries and native codecs. The exact native JSON bridge is
  `workflow_encoding.go`; do not duplicate byte-identity policy elsewhere.
  `New(app)` retains caller-owned lifecycle and native scope behavior. Keep
  lifecycle/admission models, race tests, SQLite process restart and explicit
  PostgreSQL acceptance aligned. No DSL, generated jobs or agent policy belong
  to this surface.

- `internal/patternsyntax` owns the portable Go/ECMAScript bridge. Export derives
  syntax from the admitted Go tree; import admits a bounded ECMAScript grammar
  before Go parsing and translates direction-specific escapes. Never use Go
  compilation alone as evidence that an imported pattern preserves meaning.
  The importer retains fatal admission errors for its rendering planner; all
  transport validators derive their behavior from the normalized DSL pattern.
  Keep actual Go/Node agreement, generated contracts and the bounded witness
  proof aligned; the proof does not establish arbitrary parser correctness.

- Same-path Go artifact composition owns declaration identity after sections
  render. `generator.mergedGoSection` retains all non-header sections and delegates
  named definition admission to one private AST owner. Section categories are not
  declaration keys. Preserve init/blank occurrences, atomic const groups and tuple
  bindings, compiler directives, import/package agreement and stable conflicts.
  The ordinary File finalizer still owns formatting and pattern lowering; do not
  add per-renderer name suffixes or public section identity metadata for this.

- Mapped scalar decoding shares one `scalar_element` partial across HTTP request
  query/header/cookie and response header/cookie consumers, including JSON-RPC
  request metadata. Carrier lookup supplies raw contents and independent presence;
  that owner applies requiredness, defaults, conversion and validation. Never
  infer scalar absence from empty text. Preserve collection codecs, first-value
  headers, custom text conversion and framed Authorization as separate protocols.
  Keep `http/codegen/tla/scalar_binding_presence` and mounted regressions aligned.

- OpenAPI import applies schema annotations after structural normalization in
  `schemaAnnotations`. Nullable branch selection cannot erase authored outer
  labels or positive read/write/deprecation flags. Extension composition clones
  the branch map before applying outer keys. Renderers consume this normalized
  owner; do not restore annotations independently in composition cases.

- JSON-RPC runtime notification eligibility derives from `invalidRequest` through
  one private `isNotification` predicate. HTTP/batch and streaming protocol paths
  share it; ID absence alone cannot suppress an invalid-envelope response.
  Generated typed adapters receive admitted envelopes and retain HasID-based
  completion. Keep envelope eligibility and request-completion models aligned.

- `pkg.ResolveErrorResponse` owns the complete wire error's named identity and
  permitted remedy. Its private single-cause step is shared with message
  resolution; independent joins never contribute branch bodies or traits.
  HTTP/JSON-RPC runtime and mapped encoders, plus the generated gRPC mapper,
  directly assert that resolved owner. Keep original errors for logging and
  custom formatters, preserve message-only wrapper overrides, and leave general
  diagnostic extraction and gRPC native/aggregate classification unchanged.
  Do not restore tree-wide `errors.As` inside wire body selection. Keep the
  existing error-disclosure model and actual mapped transport checks aligned.

- Request analysis records whether raw ownership or a mapped Content-Length needs
  preparation completion. The shared request encoder defers
  `http.FinalizeRequestEncoding` until all body factories/codecs have run. That
  runtime owner reconciles framing and closes unpublished bodies on failure;
  zero-length EOF verification shares one close decision with cancellation.
  Explicit zero is admitted only for POST/PUT/PATCH, the methods for which pinned
  Go HTTP/1 and HTTP/2 preserve the field; reject other methods before publication.
  Preserve positive streaming/GetBody, absent framing, and all error causes.
  Keep `http/tla/request_framing` aligned; do not add raw/form/JSON-RPC framing
  policies or cleanup wrappers in client endpoint renderers.

- Required reconstruction coverage belongs to one private expression query over
  logical fields, effective runtime bodies and resolved bindings. References,
  defaults and error dispatch selectors are not missing-value sources. Preserve
  view projection and raw/custom-codec boundaries. `OrderedResponses` owns the
  stable tagged-first order used by transport IR and JSON-RPC's first-response
  coverage; do not duplicate that selection policy in validators or renderers.


- The logr adapter normalizes alternating arguments in one private `logrFields`
  owner shared by Info, Error and WithValues. Preserve ordered duplicate fields,
  existing key conversion and independent bound/event normalization; never mutate
  caller slices or move malformed-argument policy into output formatters.

- OpenAPI import assigns physical Go fields through one object-local plan in
  `objectFields`. Reserve natural and inherited names before allocating with
  NameScope; error methods participate in the same inventory. Keep JSON property
  identity and property order, and emit derived-only metadata overrides without
  mutating shared bases or adding new schema-reference initialization edges.
  The existing protobuf namespace remains independent.

- Typed request media is admitted once on the effective HTTP endpoint and carried
  through Request IR into generated client publication and OpenAPI. Keep exact
  authored MIME spelling while the shared httpcodec selector owns JSON/+json
  decoding; importer request-mode admission uses that selector too. Publish only
  inside the supplied-body branch before the custom encoder factory. Reject
  competing static/dynamic header owners and incompatible framing at expr, not
  in renderers; do not add endpoint codec negotiation or rewrite custom headers.

- Sink filter identity and members are one versioned replicated-map CAS value.
  `changeSinkMembership` owns every mutation; admission reads authoritative Redis,
  rejects legacy/expiring state and unknown existing groups, and only previously
  admitted registrations may restore missing identity. Empty membership retains
  identity; group cleanup compares the decoded empty record atomically before
  destruction and preserves groups with pending entries. Keep membership
  persistent until coordinated Stream.Destroy. Version 2 stores each member's
  heartbeat with its registration age; stale retirement compares the observed
  member through the same CAS as refresh. Do not restore a separate heartbeat
  authority. Cleanup reconciles persistent members with native inventory, using
  member freshness and the atomic pending-entry deletion guard.
  Native absence alone must not retire an in-flight join.
  `streamEvents` owns terminal rejection XACK for fresh/claimed Sink events;
  Reader rejection does not ACK, and accepted events remain application-owned.
  Preserve the filter-membership/disposition and heartbeat-retirement models,
  their distinct pending-entry assumptions, and coordinated migration controls.

- Sink active registrations own each stream's authored group-start selector and
  unfinished recovery. Read, rotation and existing keepalive paths use one locked
  reconciler: publish membership before absent-group creation, never reset a live
  group, and exclude cleanup-only map handles. Keep positive retry backoff and
  removal/close ordering; the group-recovery model does not promise deleted PEL
  recovery or network-bounded shutdown.

- Response Tag admission binds a logical String-kind result field once in expr.
  The shared transport IR retains that identity; HTTP response analysis lowers
  actual service/projected field names, nominal types and presence into one
  comparison/assignment plan. HTTP and JSON-RPC renderers consume the plan, not
  independent pointer or literal guesses. Keep first-match/fallback ordering and
  JSON-RPC first-response decoding separate from physical field lowering.

- `grpc/codegen.reserveProtoServiceSymbols` records the pinned protoc service
  generator's actual package declarations before message allocation. The existing
  protobuf NameScope allocates inferred names; message collection checks explicit
  names against the same inventory. Keep conditional stream aliases and method
  constants aligned with actual generated declaration tests. Preserve canonical
  service/RPC identities and import-independent message references; do not fix
  collisions separately in converters, templates or transport import aliases.

- JSON-RPC typed-error selection derives the effective `ErrorName` selector in
  expr and carries it through transport IR into each alternative. One generated
  method decoder serves unary, SSE and WebSocket adapters. Runtime selection
  checks raw selectors before defaults, isolates candidate response/body state,
  and requires exactly one valid result. Unexpected eligible decoder errors beat
  success; `internal/jsondecode` shares the existing structured conversion
  mismatch contract with untagged unions. Preserve raw unmapped envelopes and
  underlying failure causes. Do not infer identity from generic `ErrorData.Name`,
  impose new schema admission, or duplicate selection in stream adapters.

- Imported string formats select their carrier and validation together through
  `stringRepresentation`. Encoded byte schemas use String plus the shared
  Base64 format; renderers, examples and admission consume that same decision.
  Raw binary admission follows actual wire occurrences through references and
  structural children, with path-local recursion guards. Do not cache a raw
  occurrence's permission globally or translate individual encoded constraints
  independently. Preserve native Bytes semantics and exact encoded literal text.

- `expr.ElementName` preserves the whole suffix after the first colon. Admission
  validates effective physical header/cookie names through one HTTP token predicate
  at the existing binding and response-cookie owners. Keep query/body names intact;
  do not truncate mappings or reproduce protocol grammar in transport templates.

- `http.AddRequestCookie` and the shared parameter-cookie owner validate complete
  raw pairs before publication, then write them verbatim without net/http quoting.
  Data alphabets, edge whitespace and names are checked before header mutation. The shared HTTP request encoder
  formats values and preserves presence, then calls this owner and wraps failures
  as encoding errors before Do/Dial. JSON-RPC HTTP consumers reuse that encoder.
  Request publication does not apply response attributes or deployment policies;
  avoid separate grammar or escaping in templates.

- HTTP codegen's typed transport formatter consumes normalized wire types,
  actual field carriers and the analyzed custom String text-codec fact. Custom
  scalar publication uses fmt.Stringer text through this owner across request and
  response mappings; never infer physical string storage from logical String. Request and response header lists share element
  conversion before the standard list codec; JSON-RPC reuses the request path.
  Preserve nil/empty and native default literals, and never cast whole slices
  from named elements to primitive elements. Scalar query/cookie adapters reuse
  the formatter; escaping, custom codecs and framing stay with their owners.

- Integer `struct:field:type` storage is transparent and stays admitted,
  whether narrow, cross-signed or opaque. Representability is checked per value
  at each text boundary. `internal/representation/integer.go` is the single
  classifier and checked-conversion core; it serves F1 constructors and HTTP.
  Transport data keeps the actual service attribute and context
  (`fieldAttribute`, `fieldContext`); never fabricate physical metadata or infer
  storage from namedness.
  - Encoding converts storage to the wire carrier with the check, then formats
    it, in `renderIntegerText`, `renderIntegerValue` and `integerElementText`.
  - Decoding parses in the wire domain, then converts to storage with the same
    check before assignment, in `integerDecodeCheck`, `integerSliceAssign` and
    `integerPointerAssign`.
  - Failures use the existing owners: an encoder error before `Do`, a response
    error before `WriteHeader`, `InvalidFieldTypeError` on decode, and styled
    closure returns.
  - Ordinary scalar and array path builders print faithful decimal text
    derived from numeric storage (`renderIntegerDecimal`), never through
    `fmt.Formatter` or `fmt.Stringer`, and without validating;
    `BuildRequest` preflight rejects the value.
  - Native storage keeps its exact bytes.
  - Keep `internal/representation/tla/integer_text_boundary` and
    `TestIntegerTextBoundaryGenerated`/`TestIntegerTextBoundaryJSONRPC`
    aligned.

- Service package symbol analysis allocates every emitted interceptor Info and
  accessor interface before nominal user types. Store those public identities in
  `InterceptorData` and consume them in declarations, wrappers and examples;
  server/client declaration union and file reanalysis must not allocate again.
  Interceptor method names remain a separate namespace. Reserve only emitted
  accessor roles, and preserve located type import identities.

- `codegen.InitStructFields` consumes the canonical nominal scope and located
  import aliases of its target representation. Constructor local variables never
  reserve package type names. Preserve that scope for primitive casts and nested
  collection transformations; do not replace it with `NewNameScopeLike`. HTTP,
  JSON-RPC and gRPC constructor/CLI callers share this boundary. Problem responses
  retain their independent runtime carrier scope. HTTP response analysis selects
  one service/view AttributeContext and retains it privately through constructor
  finalization: return declarations and mapped-field casts derive package and
  nominal scope from that context. A package-only view repair loses allocated
  collision names. Keep the constructor-context model and generated controls in
  `http/codegen/tla/response_field_storage` aligned.

- Explicit HTTP response bodies detach before field initialization and naming
  metadata writes. `bindValueSource` alone grants private binding provenance;
  controlled copies retain it without manufacturing it from source ancestry.
  Value occurrence capture and generated wrappers preserve that provenance.
  Shared value-plan alias pairing first matches ordinary ancestry, then allows
  explicitly bound representation aliases to reuse the semantic source. Keep
  binding authority in memo identity and stop inherited authority at structural
  children. Declaration naming, constraints, exact member mapping and cyclic/
  foreign rejection stay independent. Do not mutate recursive authored body
  declarations or flatten importer aliases to make transport plans succeed.
  `expr/tla/schema_declaration` and direct binding/memo/recursive controls cover
  this boundary.

- `codegen.concretePresenceAttribute` consumes effective root nullability when
  extracting a presence carrier. Copy and clear the complete named alias spine;
  preserve source declarations, nominal identities and structural child edges,
  including recursive nullable fields. Validation, transformations, default
  representation and helper naming consume this same operation. Do not clear an
  entire structural graph or compensate in HTTP body cloning. The alias-spine
  model beside validation-carrier and compiled nullable-import controls cover
  this boundary.

- `codegen.renderCollectionConversion` owns native array/map allocation and nil
  preservation for root, field and nested conversions. Declare new targets before
  guards; clear existing targets for nil sources, while nonnil empty collections
  retain supplied storage. Keep element conversion and named type identity in the
  existing array/map renderers. Do not add constructor or transport nil patches.
  Required-array encoding, explicit presence wrappers and absent-only defaults
  retain their owning policies; ordinary field nil guards must not duplicate
  collection conversion. Reuse the projected-presence model and compiled root,
  nested and mounted named-header regressions.

- `AttributeContext.IsPrimitivePointer` derives native primitive field storage
  from `expr.ServiceFieldLayout`, the declaration owner. Resolve actual mapped
  field identity before checking requiredness; missing fields, collections,
  objects and unions are not primitive pointers even in projected contexts.
  Explicit presence carriers retain their separate storage. `FieldPresence` owns
  transport wrappers. Selected-body conversion and transport bindings consume
  this same query; do not add template dereference exceptions or restore a
  selected-body-only classifier.

- `internal/headerlist` owns schema-based HTTP collection framing and item
  admissibility. Expr validates effective mapped defaults/enums/examples on a
  detached mapping initialized by the existing transport binding owner. Runtime
  `http.HeaderValues` and `SetHeaderValues` own actual field presence and redacted
  error context; HTTP request/response codecs and JSON-RPC request codecs
  consume them. Preserve nil versus empty through scalar conversion and
  route response defaults through the same encoder. Keep scalar/cookie grammars
  independent and reject generic Set-Cookie arrays; do not restore template-local
  joining, physical-line decoding or invented quote/percent escaping.

- `expr.SecurityExpr.RequiredScopes` owns the requirement-to-scheme scope
  intersection in authored requirement order. Authorizer SchemeData and OpenAPI
  IR consume this projection; keep required scopes on each requirement's fresh
  scheme data and preserve them through Dup. Globally deduplicated transport
  schemes do not own OR-branch authentication decisions. Keep union-based
  unknown-scope admission. SchemeRequirements binds explicit names to scheme
  identity: OAuth scopes must be declared; non-OAuth roles need no inventory.
  ScopeFor and RoleFor add to shared Scope requirements. Deep-copy these arrays
  on inheritance and include them in requirement identity. Import planning owns
  normalized requirement validation; OpenAPI exports both OAuth scope arrays and
  non-OAuth role arrays. Keep expr/tla/security_requirements and the generated
  credential regressions aligned; role assignment remains application-owned.

- `expr.SchemeExpr.FlowScopes` owns effective OAuth inventories: nil inherits
  scheme defaults, nonnil empty replaces them. ScopeNames projects available
  names only for requirements and callback discovery. Import, OpenAPI export
  and generated OAuthFlow maps retain each flow's names and descriptions. When
  any flow overrides defaults, resolve every runtime flow explicitly so the
  available-name union cannot leak into inherited inventories. Keep the bounded
  model in expr/tla/oauth_flow_scopes aligned; token grants remain app-owned.

- `service.assignClientMembers` owns the service Client receiver: reserve all
  authored methods, record synthetic mixed-stream method names, then allocate
  endpoint fields. Rendering consumes these records; constructor arguments and
  interceptor wrapper symbols retain their separate owners. Reuse the client
  member model and rendered/member-routing checks across receiver boundaries.

- `grpc/codegen.finalizeServerMembers` owns the native gRPC Server receiver.
  Reserve canonical protobuf RPC methods, resolve the unimplemented-server
  embedding, then allocate handler and conditional admission fields in service
  order. Render every declaration and reference from those identities. A
  colliding embedding uses a private type alias, preserving protobuf's mandatory
  method set; its name must avoid both receiver roles and emitted package/import
  bindings. Keep `serverPackageNames`, emitted-declaration inventory tests,
  FileData import reanalysis and mounted protobuf registration aligned. Decoder
  helpers and canonical service/protobuf identities retain their separate owners.

- `http/codegen.finalizeClientMembers` owns HTTP/JSON-RPC concrete Client
  receiver roles after endpoint analysis and before constructor reservations.
  Reserve actual conditional fixed members, allocate endpoint factories in
  service order, then request builders, per-endpoint Doers and mixed HTTP stream
  factories. Allocate and cache HTTP operation groups from the same scope;
  rendering and package constructor reservations consume that plan. CLI transport
  calls use the endpoint record while interceptor selection keeps canonical
  service identity. Keep import reanalysis, complete emitted-member inventory,
  mounted dispatch and the client-member model aligned. Canonical service Client
  and native gRPC receiver namespaces remain separate owners.

- `http/codegen.finalizeServerMembers` owns concrete HTTP/JSON-RPC server field
  identities after transport analysis. Reserve actual fixed receiver members,
  allocate endpoint handler and streaming-endpoint roles separately, and allocate
  file-handler fields in that same receiver scope. JSON-RPC WebSocket fields are
  copied into the service stream, so reserve both receiving namespaces. Render
  declarations, initialization, mounting, middleware, dispatch and stream copies
  from those recorded identities. Preserve canonical service methods, wire names,
  package helpers and import-independent names through FileData reanalysis. Keep
  the server-member model and mounted routing controls aligned; client and gRPC
  receiver naming are separate owners.

- `expr.RootExpr.validateGoRepresentation` admits framework-owned key storage
  at each map occurrence before finalization/capture, including unused types
  and errors. Follow named declaration edges; reject native Bytes, arrays and maps while preserving object pointers, Any and actual
  primitive Go overrides. Keep author-owned custom Go types opaque. Do not put
  this role-specific check behind shared key-type validation or duplicate it in
  MapOf or transports. The map-key admission model and compiler controls cover
  value/key reuse and retained representation boundaries.

- `expr.validateUnionBranchIdentities` admits logical names and effective tags
  within each evaluated union before generator capture. Reuse `AttributeName`
  and `UnionVariantTag`, including occurrence/named-type metadata precedence;
  preserve preparation's forward-reference resolution. Apply the check to both
  tagged and untagged unions without rewriting branches or imposing global/Go
  naming uniqueness. Keep the value capture integrity guard and the union
  admission model, direct evaluator and actual CLI rejection tests aligned.

- `http/codegen.buildCLIArgumentPlan` owns selected endpoint-bearing service order
  and the parser/example dependency sequence for HTTP and JSON-RPC. Keep exact
  service and endpoint identity through command-name allocation; project each
  renderer's own aliases from that plan. Do not regroup multipart and interceptor
  arguments independently or infer identity from rendered names/configurer nils.
  Mixed example CLIs select transport before parsing from each parser's allocated
  service and endpoint command inventory. Share the lookup-emission predicate
  between parser and example files. Explicit JSON-RPC flags take precedence;
  an identity present in both transports defaults to HTTP. Never infer transport
  from error text or retry malformed HTTP arguments through JSON-RPC.

- JSON-RPC generation admits only services with analyzed JSON-RPC method
  endpoints. Use the shared transport service selection for server, client, CLI,
  path, type, SSE and example generation. Preserve HTTP file-server-only service
  selection and keep generic service packages independent of transport admission.

- `expr.validateErrorNames` admits authored API, service and method error lists
  before finalization. Exact wire names are unique within each original scope;
  narrower overrides, sibling scopes and distinct Go-normalized names remain
  legal. Preserve the existing per-error checks and method/service merge order.
  Do not deduplicate lists or validate only merged method errors, which can hide
  unused or overridden duplicates. Keep the error declaration admission model
  and evaluator/CLI rejection controls aligned.

- `codegen/service.serviceSymbols` records fixed and method-derived package
  declarations before nominal types are collected. Its private
  `errorConstructorName` owner reserves emitted factories by exact wire error
  identity in the same cached NameScope, before nominal types. Declaration and
  method error records retrieve that identity; custom errors with no emitted
  factory keep an empty factory name. Do not allocate factories per reference or
  infer their spelling in transports. Method/member and stream
  adapter names have separate scopes; do not put package reservations back into
  method naming. Reuse effective security, HTTP/JSON-RPC and interceptor analysis
  for conditional declarations. Render endpoint factories, carriers, SSE events
  and method-derived interceptor wrappers from recorded identities, including
  HTTP/gRPC CLI references. Keep canonical external type names and the shared
  nominal NameScope cache. The package-symbol models and bounded artifact matrix
  cover declaration ownership; independent interceptor/protobuf/member families
  remain separate. A corrected service method identity also changes the gRPC RPC
  name derived from it, so retain descriptor and regeneration migration coverage.

- `NameScope.SetTypeFamilies` installs package-owned declaration inventories at
  the first local nominal reference. `HashedUniqueFamily` atomically reserves
  the primary and companions before caching that identity. Service/view and HTTP
  owners supply their emitted roles; `unionnames.PackageDeclarations` and
  `BranchDeclarations` own common union names used by allocation and emission.
  Reserve fixed HTTP package roles before resolving types. Keep receiver/member
  scopes independent and preserve canonical located-type ownership. Late or
  changed family inventories are generator errors, never a reason to rename
  references already captured. Keep the declaration-family model and compiled
  ordinary/collision specimens aligned. Service-owned native alias and logical
  view-suffix inventories resolve intrinsic family conflicts before returning
  companions. Preserve free natural spellings before suffixing displaced roles;
  declarations and every projection/validation call consume those same maps.
  Logical view names remain authored wire identities. Service projection and
  occurrence wrappers use stable physical-role keys in the same service scope;
  allocate each helper before its declarations and callers capture a name. Late
  projected identities never justify renaming an existing nominal declaration.

- `observability/otel.New` validates every section first (`validateSections`),
  then builds all OTLP exporters (`newExporters`, the only fallible stage), then
  builds providers (`newRuntime`) and publishes SDK globals. Exporter selection
  is per section: `Protocol` (http/protobuf or grpc), `Endpoint` host:port or a
  complete `EndpointURL`. Reject inputs the exporters would reinterpret (bad or
  query-bearing URLs fall back to localhost, gRPC ignores paths) instead of
  passing them through. Caller-supplied processors and readers are registered
  only after every exporter exists, so a failed New never owns them; components
  of a disabled section stay caller-owned. Failed construction uses
  `rollbackProviders` with a bounded uncanceled context; both it and successful
  Runtime.Shutdown consume the same reverse `shutdownProviders` owner. Attempt
  all callbacks and join errors. Disabled sections leave corresponding globals
  untouched. Every successful call publishes the runtime propagator, even with
  no provider enabled, because the global propagator is the single default for
  HTTP and gRPC instrumentation: nil `Propagators` in `HTTPConfig`,
  `HTTPClientConfig` and `GRPCConfig` omit `WithPropagators` and use the global
  obtained at construction. Do not reintroduce a wrapper-local fallback
  propagator. Keep the construction model and actual failed-bootstrap plus cleanup
  context/order/error tests aligned; do not claim atomic multi-global publication
  or forced reclamation from uncooperative callbacks.

- `observability/otel.newTraceProvider` composes SDK ParentBased around the
  existing normalized TraceIDRatioBased root policy. Preserve both local and
  remote parent decisions; invalid parents and explicit new roots use the root
  policy. Do not recreate sampling decisions in HTTP/gRPC wrappers. Keep the
  parent-sampling model, direct provider and actual HTTP propagation tests aligned.

- `observability/otel/slogbridge.NewHandler` bridges stdlib `log/slog` records
  directly to `go.opentelemetry.io/otel/log` without third-party logger or
  pre-1.0 contrib bridge dependencies. Preserve immutable `WithAttrs`/`WithGroup`
  scoping, `testing/slogtest` handler invariants, context trace/span correlation
  via `Logger.Emit`, and fail-closed `FormatError` sanitization (never forward
  raw errors to `Record.SetErr` or direct stringification when `FormatError` is
  configured). Keep canonical schema rules, redaction policies, and multi-sink
  fan-out application-owned.

- `clue/log` formatters use the standard JSON encoder for syntax. Keep ordered
  fields and duplicate names through `jsonEntry`; do not convert entries to maps.
  `jsontext.Float`/`Float32` own scalar nonfinite presentation. Complex codec
  failures remain per-value diagnostic strings. Contain rejected array starts and
  raw values using the standard encoder's unchanged-state error contract; do not
  impose a separate nesting counter or abort siblings at its depth limit.
  Text and terminal names/values
  pass through the same presentation escaping boundary, including fmt fallbacks.
  Keep direct control-character, invalid UTF-8, nonfinite, codec-error and
  ordinary exact-output tests plus bounded formatter benchmarks aligned.
- `clue/log.Context` owns logger configuration publication. Under the existing
  logger lock, detach options and their slice storage before applying updates;
  `With` may share the immutable snapshot. Preserve the logger's buffer identity
  and fields. Reusable `WithOutputs` options detach their supplied slice on each
  application and never write it. Writers, callbacks and field values remain
  application-owned. Keep the options ownership model under `clue/log/tla/`
  aligned with direct configuration, concurrent reuse and HTTP/gRPC Debug tests.
  Request-scope creation and buffer lineage are separate ownership contracts.
- `clue/log.logBuffer` owns queue, flush state and output serialization for one
  scope shared by With descendants. Fresh Context/requestContext scopes allocate
  a new owner. Queued entries retain immutable output settings from admission;
  logger configuration changes apply only to later entries. Always acquire logger
  before buffer locks; never acquire a logger from the buffer owner. Print bypass
  does not flush the queue. Keep lineage/output-selection models and transport,
  configuration and sibling-serialization regressions aligned. Application values
  and callbacks remain caller-owned; reentrant logging is outside the contract.
- `clue/log.requestContext` creates each HTTP/unary/streaming server logging
  scope from a locked root configuration/field snapshot. Start an empty buffer
  with fresh flush state and evaluate buffering policy using incoming request
  context. Optional ID metadata is supplied as initial fields, independent of
  scope creation; do not use With to clone a request's lifetime. Keep the request
  scope model and both ID/access-log modes aligned. Filtered HTTP bypass and
  application-owned context lifetime remain unchanged.

- Generated artifacts retain their write intent from rendering to live
  installation through `codegen.Artifact`. `internal/artifactpolicy` owns
  admission, including rejection of create-only files inside `gen/`, stable live
  aliases into it, and case variants of its reserved top-level name. External
  create-only writes use exclusive creation or atomic no-replace installation;
  skipped destinations are never acquired for rollback or reported as installed.
  Preserve intent across the helper JSON protocol. `Generator.Run` returns raw
  bytes shared by generation and vet, whose callers decode their own result.
  Keep the model under `cmd/loom/tla/artifact_write_intent` aligned with real
  plugin/CLI, creator-race and rollback regressions.
  The CLI transaction renders under the output root, preserves the module-relative
  output suffix, and resolves local relative replacements in its detached module
  context. External publication candidates are fully copied beside their actual
  destinations before live mutation and owned separately from rollback backups.
  Keep Link/Rename destination-local, preserve existing create-only skips without
  requiring parent write permission, and reject unrenamable gen mounts intact.
  `generationBackup` owns original-file/tree lifetime once: preserved originals
  stay protected until confirmed restore or complete installation. Cleanup reports
  unresolved recovery paths and cannot delete protected originals. Successful
  commit authorizes discard; failed discard retains cleanup responsibility.
  Keep disposable external candidates separate, preserve joined rollback errors,
  and use the bounded `BackupRecovery` model/native correspondence controls.
- `pkg.ValidateFormat` owns hostname validation: complete ASCII label syntax,
  63-byte labels, 253-byte text excluding an optional terminal root dot. Keep
  this shared by generated transports and design validation. The existing
  gojsonschema v1.2.0 checker rejects root dots and allows overlong 254/255-byte
  unrooted text; IDNA conversion has different Unicode/Punycode semantics.
  Use the bounded standard-library regex here instead of adding either policy
  as a runtime dependency. Host existence and IDNA processing stay caller-owned.
- `internal/encodingmeta.ResolveJSONField` owns authored tag normalization and
  omission resolved against actual field storage. `expr.ServiceFieldLayout` is
  shared by service declarations and canonical Extend identity; run identity
  checks after inherited defaults finalize while retaining authored provenance.
  HTTP `representation.ResolveField` owns decoder wrappers and pointer choices;
  declarations and value projection consume its same resolved JSON action.
  Restore registered named layouts before selecting fields. Automatic omission
  preserves supplied empties and native zeros; full tags keep their intent,
  including both omission predicates. Opaque replacements keep their codec policy.
  Do not infer absence from arbitrary IsZero methods or restore a transport-only
  tag merger. Keep the [omission model](../../../codegen/tla/json_omission/README.md),
  carrier ledger, generated HTTP/RPC wire and OpenAPI example controls aligned.
- Selected body member identity is resolved once by
  `http/codegen.selectBodyField`: logical origin and actual object key retain
  design semantics, while `GoifyAtt` supplies the declared Go member. Request,
  response, error and detached body constructors consume that binding. Do not
  reconstruct physical selectors from logical names in downstream renderers.
  Keep the [selected-body identity model](../../../http/codegen/tla/selected_body_field/README.md)
  and renamed/mapped/whole-body generated controls aligned. Physical storage is
  independently derived from the canonical declaration layout below.
- Selected primitive body fields retain their enclosing declaration storage
  through `http/codegen.serviceFieldPrimitivePointer`, derived from
  `expr.ServiceFieldLayout` with the actual service/view context. Client result
  constructors use it for addressing; request extraction retains its admission
  guard, and response conversion preserves native source pointer absence in its
  body reference and guarded initializer. Nullable/custom-presence wrappers are
  already values; do not address or dereference them as native pointers. Keep
  [response field storage](../../../http/codegen/tla/response_field_storage/README.md)
  aligned with generated constructor and mounted nil/empty/value controls.
- `http/codegen.ResponseEncodePlan.BodyValues` owns complete response values by
  body/view variant, including selected fields that need no constructor. HTTP
  encoders, HTTP WebSocket final results and JSON-RPC framing consume these same
  expressions. JSON-RPC endpoint result binding also derives from the effective
  body's presence, while WebSocket forwarding retains its source. A named empty result is not evidence of a body. JSON-RPC binds the
  canonical projection source in a private rendering scope;
  do not restore constructor-only/raw-result fallbacks. JSON-RPC authored response
  Header/Cookie mappings are rejected once by prepared endpoint admission; delete
  metadata capture/decoder branches, retain one configured encoder invocation per
  emitted HTTP envelope, and preserve separately owned view/CORS/middleware metadata. Mixed SSE events retain their
  distinct StreamingResult source. Keep the
  [response projection model](../../../http/codegen/tla/response_projection/README.md)
  and mounted selected-body, notification, codec and view controls aligned.
- JSON-RPC request IDs bind once in `expr.JSONRPCIDBinding` before body
  projection. Transport IR and `http/codegen.JSONRPCIDData` retain source
  identity and physical storage. Decode the envelope through the shared field
  validation/conversion owners before constructing the service payload; never
  inject IDs in handlers. Params projection excludes the field across HTTP,
  SSE and WebSocket clients, including ID-only requests and CLI builders.
  `RawRequest.HasID`/`ID` remain protocol correlation, independent of service
  defaults. Client notification handling consumes the request encoder's decision
  without running custom codecs again. Keep the envelope admission model and
  mounted carrier/streaming tests aligned.
- Design DSL is the source of truth; evaluated semantics belong in `expr`.
- `RootExpr.Prepare` composes `Extend` after promoted union naming and before
  dependent transport preparation or validation. Preserve authored overlays and
  source provenance during DSL execution; compose detached occurrence graphs
  through the existing effective-constraint owner. Finalizers and consumers
  must not reselect inherited fields or simulate a separate base precedence.
  Defaults compare resolved values against the complete effective contract;
  `internal/encodingmeta` owns the shared custom-type representation tuple,
  JSON tag normalization and explicit-presence override facts. Composition and
  codegen consume those owners; JSON identity/options compare under effective
  containing requiredness, including retained Extend parent constraints. Named
  field recursion is valid; reject inheritance cycles separately and detach
  snapshots only after referenced effective shapes are complete.
  Keep `expr/tla/effective_design` and its ownership/transport regressions aligned.
- Effective named-type constraints have one immutable `expr` owner per value
  occurrence. Derived enums refine ancestor enums, defaults are selected then
  checked against the complete effective contract, numeric and length bounds
  conjoin, pattern and format clauses conjoin in current-to-base order with
  exact duplicates retaining current provenance, and required fields union by
  finalized member identity. `EffectiveValidation` retains original provenance;
  `Lowered` is a detached predicate-equivalent physical carrier whose later
  query derives physical provenance. Lowering stores selected enum membership
  as clauses rather than re-authoring `Values`; `EnumCandidates` separately
  reports filtered representatives and distinguishes absence from a present
  empty domain. Shared `validationDomainErrors`/`validateEffectiveDomain` admission
  checks every authored layer before tighter-bound folding can hide negative
  lengths, then rejects contradictory effective numeric/length endpoints. Local
  ValidationExpr, named ancestry and Extend use this owner; do not reintroduce
  transport/composition interval checks. Endpoint admission does not solve
  machine-carrier representability or arbitrary pattern satisfiability. Keep
  `expr/tla/constraint_domain` and direct/DSL checks aligned.
  Renderers may retain authored overlays for
  schema composition, but must not select semantic precedence independently.
  `Reference` remains object-template copying rather than named-type ancestry.
- Mapped attribute preparation retains the eliminated named declaration edge
  before existing constraint parents. Keep inherited enums at their declaring
  occurrence; never copy a selected public validation carrier onto a refined
  body as newly authored constraints. Controlled ancestor-enum projection matches
  logical attribute names while preserving target wire spelling. OpenAPI enum
  emission and schema identity consume the same checked annotation owner, even
  without local validation. Raw example-seed hashing remains structural. Keep
  `expr/tla/prepared_enum_provenance` and generated body/spec controls aligned.
- `internal/exactnum.Number` owns immutable exact numeric values across DSL,
  source import, expressions, native thresholds and JSON Schema. Preserve native
  float values and original JSON/YAML numeric kinds; source adapters own grammar,
  aliases and merge precedence before handing off exact values. Consumers must
  not round through Float64 or reinterpret a number's textual spelling. Generated
  validators derive directed thresholds for their concrete native type.
  Required schema defaults/enums consume checked value-plan projections; defaults
  use the final contract, while enum clauses retain their declaring occurrence
  through nested refinement. Keep known builtin checks even beside opaque codecs.
  The value-contract Lean model and extraction/conformance tests state the limits
  of the proof; cross-language token checks establish exact wire preservation.
- `expr.primitiveValue` owns primitive source admission and normalization for
  both `IsCompatible` and typed value resolution. Integer values must fit the
  declared carrier using exact limits; preserve concrete source-type eligibility
  and existing float literal rounding/underflow. Do not add renderer range guards
  or reject redundant numeric predicates merely because the bound is outside the
  carrier. Required defaults/enums recurse through the value owner; optional
  examples retain their existing partial-shape contract.
- Numeric example synthesis selects the concrete representation with `unalias`
  while retaining the occurrence's effective bounds. Named integer and Float32
  aliases must not enter the Float64 path merely because their outer kind is
  `UserTypeKind`. Keep this in `expr.byMinMax`; collection construction must not
  coerce wrongly typed examples. The direct numeric-alias tests cover all numeric
  kinds, inherited/occurrence bounds, exact and exclusive bounds, and typed arrays.
- `TransformAttrs.DefaultForField` owns conversion default admission: selected
  target default plus actual source absence capability and target materialization
  timing. Go and protobuf emitters consume the same record. Native scalar zeros
  are supplied; nil-capable storage and absent Optional/Nullable can default.
  Metadata storage overrides precede semantic kinds; pointer targets retain
  absence for selected-view validation. Required admission precedes conversion.
  Keep the [default application model](../../../codegen/tla/default_application/README.md)
  aligned with mounted CLI/body, protobuf bytes, custom storage and view controls.
- `AttributeContext.DefaultValue` owns native default materialization from the
  resolved `expr` value graph and target field layout. Shared and protobuf
  transforms use it after their existing application gates. Preserve member
  identity, registered named layouts and explicit custom/raw codec boundaries;
  reject authored members without native storage instead of discarding them.
  Nested default expansion tracks active value identities and rejects cycles.
  Keep the default-representation models and generated transport controls aligned.
- `expr.valueViewPlan.project` preserves intrinsic result declaration Nullable
  independently of copied occurrence Nullable and selected-view requiredness.
  Keep declaration cache identity keyed by source and selected view; a nullable
  field must not promote its shared declaration. The
  [projection nullability model](../../../expr/tla/project_nullability/README.md)
  covers this boundary; generated selected-view physical carriers remain a
  separate service-codegen obligation.
- Shared validation distinguishes complete named definitions from occurrences.
  `NamedValidationFunction` resolves the callable identifier, physical carrier
  and static field mode; consumers must use that same owner for declarations and
  calls. Preserve physical naming metadata at the occurrence edge while deriving
  parameter presence from the intrinsic named declaration; local Nullable and
  predicates must not redefine it. Keep the physical identity model and actual
  shared/protobuf scope regressions aligned. Named validator eligibility must
  restore registered layout at every named boundary and visit shared attributes
  separately under distinct physical modes. Sum-union eligibility and rendering
  share branch context and structural pointer presence, including branches with
  no authored predicates. Keep `codegen/tla/validation_layout` aligned with the
  nested-union, optional-view and both-order layout regressions. Intrinsically nullable named types
  retain their wrapper when called,
  while occurrence predicates inspect the unwrapped value. Anonymous object and
  enum guards use the same occurrence carrier fact without clearing child field
  layout; reset that fact when traversing a child. Keep the validation-carrier
  model and generated anonymous-object controls aligned. Recursive occurrences
  call complete definitions with their diagnostic path, never copy an in-progress
  buffer or impose an artificial traversal depth. Keep the recursive-validation
  model and finite generated-tree/nullable-carrier controls aligned.
- `pulse/streaming.prepareReaderCursor` owns one-time newest snapshots for Reader
  construction and stream addition. Keep the authored start mode separate from
  concrete per-stream cursors. Perform lookup before publication, outside the
  Reader mutex, then recheck duplicate/closing state before attachment. Preserve
  explicit positions without lookup and propagate lookup failures without
  changing active reads. Registration identity and shutdown termination remain
  separate obligations; the cursor snapshot model does not prove either.
- Reader and Sink subscriber admission uses `registerSubscriber` under the
  owner lifecycle lock. Closing or closed owners return an already-closed
  channel; only an admitted subscriber can start delivery. Sink first admission
  activates both read and idle-claim workers once under that same lock, accounting
  for both in the wait group before launch. Constructor membership and keepalive
  remain eager. Keep the sink_activation model and native pending-entry controls
  aligned; activation is not reset when all subscribers unsubscribe. Keep this
  admission rule separate from bounded I/O and concurrent Close joining.
- Reader registrations own stream identity and cursor together. Public add/remove
  membership shares one locked key lookup; completion retains instance identity.
  Snapshot ordered
  registration references and detached Redis arguments at read admission, retain
  those references through reply/fanout, and advance only the identical installed
  registration under the Reader lock. Remove/re-add cannot receive an old read's
  cursor. Already-admitted events may still be delivered; this is not a drain
  guarantee or a shutdown-termination fix. Keep the reader-registration model
  and synchronized reply/fanout regressions aligned.
- Shared analysis belongs in a shared IR rather than being independently
  rediscovered by transport renderers.
- `expr/http_error_name_status.go` owns admission of explicit HTTP status-derived
  error identity: one effective response per status, a custom ErrorName whose
  constraints accept the declared name, and no competing wire mapping. Carry
  the resolved field through transport IR into the ordinary constructor inputs;
  derive implicit body exclusion and response-contract header omission from
  that source. Required mapped headers remain strict. Keep the
  `expr/tla/status_error_identity` model and generated HTTP/OpenAPI tests aligned.
- OpenAPI response accumulation belongs in `openapi/internal/ir`: collect every
  alternative before projecting one response per status. Merge media maps and
  schema alternatives, intersect header requiredness, and reject conflicting
  metadata rather than selecting the last declaration. Runtime response order
  and individual response contract cases remain transport-owned. See the
  [response media model](../../../http/codegen/openapi/internal/ir/tla/response_media/README.md).
- HTTP and JSON-RPC body declarations derive from registered prepared body roots.
  Register server response roots after view projection; declaration membership
  and branch validator requirements consume that same graph. Retain response
  declaration contexts and finalize their validators after all prepared roots
  are registered; first allocation cannot decide eligibility because a later
  union may need an earlier ordinary response type. Preserve allocation order.
  Allocate each union
  once by its existing physical Go identity, then retain separate client/server
  membership and visited sets. Discover client roots in established endpoint order
  before server-only roots to preserve allocated names. Never emit a client-only
  union in a server package or add unreachable branches to satisfy it. Keep
  `http/codegen/tla/union_declarations` and its projection controls aligned.
- Shared sum-union validation derives selected-branch presence from the physical
  scope reference used by declarations. Reset the branch's concrete-value fact
  without discarding its child field layout: pointer storage requires a value,
  nil collections still run predicates, and explicit nullable carriers retain
  their presence semantics. Pointer presence itself requires a validation case
  even when the branch has no value predicates. Never infer representation from emitted validation
  text. Keep `codegen/tla/union_branch_carrier` and the direct/generated carrier
  regressions aligned; validator eligibility and JSON decoding remain separate.
- Shared union transformation admits direct named-object helpers only for
  concrete source and target carriers. Nullable branches must reach attribute
  dispatch first, so the existing presence owner unwraps the value, calls the
  concrete helper and preserves absent/null/value states. Helper collection and
  invocation must agree on physical carriers; a name-only repair is insufficient.
  Keep `codegen/tla/union_transform_carrier` and direct/generated controls aligned.
  Named-object helpers preserve nil according to their resolved pointer carrier.
  Requiredness belongs to each occurrence's validation and must not affect the
  shared helper or make its behavior depend on which occurrence is visited first.
- `codegen/uniongen` owns the common Go union declaration and codec emitter.
  These public codegen packages are also the plugin extension boundary. JSON-only
  plugins set `Type.JSONOnly`; built-in service and HTTP emission retains form
  codecs. Plugins supply finalized expressions and NameScope-derived references.
  `codegen/unionnames.Resolve` owns branch member allocation for core generators
  and plugins: storage fields avoid fixed and branch methods, while sanitized
  accessor collisions receive stable suffixes without changing wire identity.
  Populate both `uniongen.Field.FieldName` and its required `MethodName` from that
  allocation. Transforms, validation and transport adapters consume the same
  names; do not derive members independently with `Goify` or alias a conflicting
  storage field back to its old name.
  Service and HTTP analysis supply that model; service-only validation helpers
  stay in service analysis. Keep untagged occurrence matching in
  `codegen/unionjson`, and do not fork emitted union methods by transport.
  Tagged branch JSON admission consumes the `expr.AllowsNull` fact carried in
  `uniongen.Field`; a value property is mandatory even when it permits null.
  Service, projected and HTTP analysis must retain that semantic fact rather
  than infer it from physical type names. Keep the null-admission model under
  `codegen/uniongen/tla/null_admission` and generated wire controls aligned.
- Put design-semantic vet rules over the evaluated `expr` graph. Use Go source
  analysis only for module adoption facts that the graph cannot contain. A
  source analyzer must report when an active target-module package lacks
  complete syntax or type information, without repeating usable-package or
  dependency diagnostics. Route conflict analysis must use exact typed
  method/path constants from active source files and skip dynamic expressions
  rather than infer speculative runtime overlap.
- Classify heuristic vet rules as warnings and provide a scoped suppression.
- Do not infer error properties from HTTP status in vet. The retired
  `server-error-fault` rule contradicted independent authored traits and valid
  all-false 500/temporary-only 503 contracts. The separate 429/502/503
  retry-guidance query consumes error traits/remedies and that response's
  evaluated header mapping, recognizing Retry-After by case-insensitive wire
  identity, including optional and inherited mappings. Never infer recovery from
  body field names or another response/request. Timeout and fault do not imply
  retryability.
- Keep `untyped-semantic-attribute` conservative: never warn on `Any` alone;
  allow name-only inference only for timestamp-style names such as `*_at`,
  require explicit UUID evidence for IDs, and ignore ambiguous descriptions
  that describe multiple possible shapes.
- Keep `service-not-mounted` opt-in through API metadata. Scan typed `Mount`
  calls only in the configured consumer packages, count calls in conditional
  branches, support multiple packages, and let service metadata suppress an
  intentional omission. Do not infer runtime reachability or enable the rule
  for library modules that omit the metadata.
- Fingerprint the evaluated design and output-affecting generation context in
  `gen/loom.json`. The fingerprint must ignore runtime-only evaluator state,
  all `loom:vet:*` metadata, timestamps, and filesystem paths, and must
  serialize maps deterministically. `loom vet` reports design skew separately
  from Loom version skew.
  `internal/designfingerprint.Design` owns the explicit canonical package and
  complete ordered evaluated roots; capture before Prepare plugins or generators
  mutate them. `Manifest` is shared by emission, staged validation and vet.
  `generator.Generate` requires the design import path; `vet.Analyze` requires
  the complete roots and origin, deriving its core root from that same input.
  Resolve relative CLI package spelling through the existing package loader.
  Reject invalid origins and nil/missing/duplicate roots; do not infer origin
  from output paths or fall back to an expr-only digest. Attribute manifests
  before comparing digests while retaining module-wide version diagnostics.
  Old unattributed manifests require regeneration. Preserve ordered-root,
  cyclic-plugin, A/B-origin and actual CLI controls; generated command comments
  may reflect invocation spelling, but manifest identity must not.

- Keep helpers package-private or under an `internal` package when only one
  codegen area needs them.
- `internal/enumvalue` normalizes already canonical builtin scalars without
  reconstructing their enum occurrence. Normalization is not admission;
  validation remains with `expr`. Do not cache schema fingerprints across
  authored occurrences or bypass value resolution for collections and codecs.
- `http/codegen.kongHelpLiteral` owns literal text at Kong help-tag emission for
  HTTP and JSON-RPC. Apply it once after flag help/default composition and at
  service/method help tags. Preserve semantic descriptions for other consumers
  and leave payload defaults untouched. Jennifer still owns Go tag quoting;
  actual emitted-tag parser and generated CLI tests check literal preservation.
- CLI JSON input has a decoding role independent of client package placement.
  `http/codegen/service_data_json_input.go` owns its detached carrier graph,
  declaration closure, validation and conversion for HTTP and JSON-RPC, including
  bare collection flags. Use existing body layout, NameScope and union validator
  owners; keep encoder declarations unchanged. Admit required members before
  defaults and preserve nullability/custom codecs through the JSON decoder.
  Keep the [CLI input model](../../../http/codegen/tla/cli_json_input/README.md)
  aligned with generated constructor and mounted CLI tests.
- CLI helpers live under the design module. Resolve the caller's workspace
  before loading and compiling the helper, and share that environment between
  both steps. Workspace mode must not receive module-only build flags; isolated
  vet module files remain the non-workspace path.
- Derive identifiers and generated directory names from design names with
  `internal/naming`. Generators call `naming.ServerDir` and
  `naming.ServiceDir` directly, the public `codegen` case functions such as
  `Goify` and `SnakeCase` and `expr.Title` delegate to it, and `expr` uses it
  to reject servers or services whose directories collide, ignoring case,
  and interceptors of one service whose `naming.Goify` names collide.
  `naming.GoifyAttribute` owns field-name overrides for both `codegen.GoifyAtt`
  and service-field collision validation. Check service data separately from
  transport mapping objects, whose names may legitimately collide as Go locals.
  Change the naming rules there only, so validation cannot drift from the
  generated paths. `naming.CLIDir` and `naming.TransportServiceDirs` record
  the client CLI tree and the transport packages of a service, which `expr`
  checks for a `cli` service; `TestCLIServiceTransportDirs` in
  `codegen/generator` fails when the generated layout drifts from them.
- Allocate aggregate CLI imports, usage functions, flag sets and flag variables in
  their shared output scope. Reserve fixed imports and parser locals, and carry
  allocated names to references instead of recomputing suffixes. Keep allocation
  data local to each server file. Generated service packages must be importable;
  the canonical service package allocator reserves `main` while preserving the
  authored service name and directory. See the [CLI identifier model](../../../codegen/cli/tla/identifiers/README.md).
- Resolve imported package identifiers with `internal/naming.ImportName` in
  import pruning, alias allocation and generator name reservation. Explicit aliases
  take precedence; unusual package declarations require an explicit alias. Keep
  file-specific local-name reservations in the owning generator.
- Use NameScope helpers (`GoTypeRef`, `GoFullTypeRef`, `GoTypeName`) for emitted
  Go type references. Never construct type syntax by string concatenation.
- Qualified collection references consume the same physical name owner as singular
  references: preserve allocated service identifiers and external declaration
  names after package selection. Do not reconstruct references with `Goify`. Keep
  collision, reservation, alias and presence controls paired with the bounded
  `codegen/tla/collection_identity` model and generated round trips.
- Shared default literal construction uses the target attribute and NameScope
  recursively for arrays and maps, including named outer containers and located
  elements. Ordinary assignments and explicit-presence conversions consume this
  same owner; never render a collection from the authored Go container type or
  maintain a separate alias formatter. Preserve typed nil versus empty literals,
  raw-JSON key/value representation and the existing default-application gates.
- `expr.GRPCEndpointExpr.ensureMetadataBindings` owns canonical metadata wire
  names before validation and finalization. Compose effective inherited security
  placements first, classify each actual source occurrence, lowercase names and
  derive `-bin` for byte storage. Reject collisions within each channel and
  publish fresh detached mapped attributes without stale reverse aliases.
  Codec and required-response-contract consumers read that same map; do not add
  downstream suffix fallbacks. Error mappings retain their source scope.
  Keep `expr/tla/grpc_metadata_bindings` and independent TCP peers aligned.
- gRPC metadata decoding owns one presence decision in
  `renderGRPCMetadataDecode`, shared by requests, response headers/trailers and
  early stream admission. `extractMetadata` resolves effective defaults into
  typed physical literals through `AttributeContext.DefaultValue`; constructors
  retain named service conversions. Default only absent optional entries, never
  supplied zero/empty or malformed text; required omission remains invalid.
  Keep `grpc/codegen/tla/metadata_defaults` and generated wire controls aligned.
  Repeated text entries retain their codec; do not claim empty-list presence.
- `grpc/codegen.metadataStorage` owns detached primitive metadata storage and
  recorded source element conversion. `extractMetadata` derives codec, validation,
  default, constructor and CLI plans from that occurrence, preserving the original
  FieldType for service construction. Lower effective constraints before discarding
  nominal declaration edges; never teach each formatter or parser its own alias
  policy. Named string elements cannot use the direct primitive-slice fast path.
  Keep the [metadata element model](../../../grpc/codegen/tla/metadata_elements/README.md)
  aligned with qualified casts, inherited constraints/defaults and mounted peers.
- Let Loom determine pointer/value semantics except at explicit transport
  validation boundaries.
- Collapse pass-through wrappers that add no behavior.
- Accumulate generated source with standard-library `strings.Builder` and
  formatted writes. Pass populated builders by pointer; never copy them.
- Keep generated transport code declarative. Move stable protocol execution to
  handwritten runtime packages, and pass typed handlers or callbacks from
  generated code without broad reflection.
- Use `codegen.Section`, `codegen.JenniferSection`, and `codegen.RawSection` for
  Loom-owned Go generation. Use neutral `.tmpl` assets only for non-Go output
  that genuinely benefits from templates.
- Never edit checked-in generated fixtures manually. Regenerate them through
  the same Loom path consumers use.
- Generated example service methods fail closed with a transport-neutral Loom
  fault. They never create placeholder success bodies, files, or stream events.
  The design remains the source of declared transport responses. The service
  interface and the example stubs render one signature per method
  (`serviceMethodSignature` in `codegen/service/method_signature.go`); do not
  derive a stub signature separately.
- The example main of a server initializes only the services whose endpoints
  it passes to a transport handler of that server (`servedServices` in
  `codegen/example/example_server.go`). A hosted service without a transport
  gets no service, interceptor, or endpoint variables.
- HTTP transport generation defaults to all artifacts. API metadata
  `Meta("http:generate", "server")` omits client, client-type, client-path, and
  aggregate CLI files while retaining service and server packages. Stale client
  directories are removed only in the safe generator post-write phase.

## Authorization Ownership

- `codegen/service/authentication.go` emits one bound authentication factory for
  secured streaming methods. Endpoints, authorization checks and allocated
  aggregate authentication accessors share its ordered AND/OR policy.
  `security.RunCheck` owns original cancellation, replacement/nil contexts and
  error precedence for both admission and Protect; it carries no success cache.
  gRPC enables admission only for an initial envelope whose every security
  alternative is fully metadata-resolvable. `grpc.AdmitStream` retains the
  original metadata snapshot; `ServeStream` retains observation and method/service
  identity after callback context replacement. Full payload validation and
  ordinary endpoint security follow admission; mixed alternatives retain frame
  waiting and order. Keep `security/tla/stream_admission` and its runtime and
  generated regressions aligned.

- `expr.MethodExpr.selectedSecurity` selects ordinary and session declarations
  together before lowering. Validation, credential injection, finalized methods
  and transport mapping share that owner. Do not add transport-specific
  inheritance or separately inherit `SessionAuths`. Keep
  `expr/tla/authentication_scope` and its direct/generated regressions aligned.
  The shared `expr/testdata.SecurityScopeMatrixDSL` corpus checks API and service
  inheritance, method replacement, same-scope alternatives and `NoSecurity`
  through generated HTTP, JSON-RPC and gRPC adapters. Extend this corpus when
  changing scope selection; assert credential callbacks, dispatch admission and
  each protocol's own failure representation. Session checks additionally cover
  HTTP carriers and gRPC metadata. Transport-specific extraction and encoding
  stay in their adapters.

- `expr` effective HTTP wire bindings own complete detached request, response and
  error mappings before validation. One plan retains physical slots, source field
  tuples, raw/Basic/Bearer codecs and security requirement membership. Coalesce the
  same source/codec; distinct sources may share a slot only as disjoint-framed,
  mutually exclusive auth alternatives. Derive credential body exclusions from
  selected bindings. Do not restore late auth/session/error mapping inference or
  independently walk API/service security scopes. Keep
  `expr/tla/http_wire_bindings` and generated HTTP/JSON-RPC/OpenAPI checks aligned.

- JSON-RPC WebSocket security admission consumes resolved wire bindings, including
  Basic and inferred session mappings. Bindings retain all source/tag roles when
  physical operations merge. Admission and finalization share the effective
  message-payload selector; every body credential role must survive with a valid
  string type. Reject unsupported handshake locations and displaced roles before
  generation; preserve supported per-message body authentication. Keep
  `expr/tla/jsonrpc_ws_admission` paired with mounted auth and DSL controls.

- Shared security analysis resolves credential selectors with `GoifyAtt` from
  the actual payload attribute. Basic username/password and API-key, JWT and
  OAuth credentials must use the same field identity as payload declarations;
  transport renderers consume that resolved selector. Scheme data also retains
  each credential's validated string type. `TaggedAttribute` resolves inherited
  tags through named payload layers before finalization. Cast named strings at callback and
  wire boundaries, and use NameScope to qualify conversions back to service
  types. `expr` rejects non-string, nullable and custom-Go credential types.
  Basic CLI arguments use physical strings; the shared field initializer owns
  conversion to service aliases. Their argument records retain each credential's
  effective default independently so flag metadata, field loading and physical
  pointer/value representation agree across HTTP and JSON-RPC. `cliPayloadArgs`
  projects direct inputs by logical AttributeData.Name before flags and payload
  builders consume them. Retain the first complete argument, whole-body carrier
  identity and ordering; never deduplicate allocated locals or change wire/server
  constructor arguments. Its fresh slice must not mutate cached argument storage.
  Keep `http/codegen/tla/cli_sources` and full generated CLI wire controls aligned.
  gRPC metadata
  records its physical decoded type
  separately from the service field type and uses `InitStructFields` for the
  constructor assignments, including pointer presence.

- `internal/securitygen.PlanBearer` resolves JWT/OAuth Authorization framing
  together with payload Required and authentication requirement membership.
  Only an optional credential omitted by another requirement may remain absent
  for a foreign Authorization scheme. Encoders frame once; decoders use the
  strict `security.DecodeBearer` before DSL validation and typed construction.
  `security.IsOtherAuthorizationScheme` owns foreign framing classification;
  malformed matching Bearer, singleton/AND-only credentials and global Required
  retain strict rejection. Authentication callbacks still select alternatives
  in declaration order and isolate failed contexts. Other mappings preserve raw
  values. Never normalize a constructed payload or guess prefixes from spaces.
  Metadata validators retain alias representation, nil guards and Unicode length.

- HTTP Basic header presence is analyzed once in `BasicAuthData`. Renderers
  send if either component is required or represented as present, and assign
  decoded fields only after a valid Basic header. An absent optional counterpart
  encodes as an empty component; it never suppresses its supplied counterpart.
  Missing/invalid headers require an error if either component is required;
  otherwise absent optional pointers remain nil. Basic analysis derives effective
  predicates from the actual credential occurrences against physical extracted
  strings. `RequestDecodePlan` owns the outer decoder's single error accumulator
  and validation barrier; Basic presence and supplied-value errors join ordinary
  errors before payload construction or authentication. Custom multipart keeps
  ordinary binding in its adapter. HTTP and JSON-RPC consume this same decoder.
  See the
  [presence model](../../../http/codegen/tla/basic_auth/README.md).

- `expr/authorization.go` owns strict coverage, typed bindings, and exhaustive
  enum/union classification. Authentication requirements remain independent.
- `codegen/service/authorization*.go` projects these expressions into typed
  evaluators, shared endpoint checks, and a deterministic static manifest.
- `security.Protect` owns execution and cancellation. Constructors and
  `Endpoints.Use` retain an outer check before short circuits and an inner check
  before service invocation. Runtime-owned middleware composition retains the
  original cancellation context and rejects continuations that drop the supplied
  context. Do not reduce this to optional interceptor wiring.
- Application checks must be read-only and repeatable. The framework guarantees
  the generated endpoint boundary, not raw service calls or externally replaced
  endpoint functions. MCP and agent adapters must explicitly enter that boundary.
- Keep policy engines, roles, relationship lookup, authorized query planning,
  per-message stream checks, and transaction-time authorization application-owned.
- Cover broken bindings and cases directly, compile generated code, exercise
  denial and middleware mutation through transports, and compare manifest bytes
  across isolated generation processes.

## OpenAPI Version Architecture

Loom emits OpenAPI 3.2.0 by default and supports a 3.1.1 compatibility target.
There is one DSL parser, one shared semantic IR, and one renderer.

- Gate emitted constructs by target version; do not fork parsers, IRs,
  generators, or canonical output paths.
- Render from the shared document model once. Apply 3.2-only transformations in
  `applyOpenAPI32`; for the 3.1 target, remove only incompatible members in
  `filterOpenAPI31` while preserving shared structures.
- Route version-dependent construction and document passes through
  `versionRouter`. Constructors declare bounded or open-ended `versionRange`
  values; when multiple constructors match, `construct` selects the one with
  the newest lower bound, while `mustConstruct` turns a missing required shape
  into an error. `runPasses` applies every matching pass in registration order,
  and the router carries constructor and pass diagnostics to the generated
  files. Keep non-versioned behavior outside the router.
- Keep shared JSON Schema features such as `contentSchema` when they are valid
  in both targets. Compatibility filtering must remove only version-specific
  members.
- Start OpenAPI contract changes in `http/codegen/openapi/internal/ir`; keep the
  `v3` package focused on rendering IR-owned decisions.
- `ir.decodeDiscriminatorMetadata` owns cross-field admission before schema
  mutation. Validate local fallbacks before representation allocation; include
  fallback references in identity, rewriting and pruning. Keep version projection
  in the existing router. See `ir/lean/discriminator_metadata` for the bounded model.
- Discriminator hints are annotation-only: FullObject retains exact-one matching
  and ParentHint retains declaration/inheritance identity. Preserve explicit keys
  exactly; derive requiredness through declared and required additional members.
  Type completion applies union keys before copies; pending constructor references
  use one idempotent occurrence lifecycle without changing ordinary declaration
  scheduling. HTTP edge removal captures only inherited discriminator/sourceType
  metadata, occurrence-first and detached. Do not broaden unrelated inheritance.
- `internal/formgen` owns generated captured JSON/native leaf calls and physical
  presence guards. Ordinary fields, Content alternatives and tagged members
  consume the same codec/Application/nullability facts. Pass actual declaration
  contexts/layout maps from HTTP registries and service/view builders; never
  infer authored policy from Go wrappers or delegate flattened object policy to
  generic reflection. Selected repeated arrays can have zero value keys; the
  discriminator proves branch presence but does not distinguish nil from empty.
- Native tagged form roots use separate captured `TaggedBranches`, never the
  untagged dispatch list. Their object fields flatten; nested complex members use
  JSON field codecs. Feed the same capture to layout, union descriptors and the
  per-occurrence OpenAPI projection, including examples. Selected repeated arrays
  normalize nil/empty wire to nonnil empty before constraints; captured JSON value
  fields retain nullability. Unsupported occurrence admission must not reject
  reusable JSON-only declarations. Keep hint/no-hint generated wire controls and
  the linked pending-completion, form-selection and tagged-projection models.
- `ir.projectPattern` owns the portable Go-to-ECMA pattern boundary. Project
  before schema reuse and rendering; carry unsupported projections through
  `Analyzer.Err` and `BodyTypes.Err` to the document generator. Runtime Go
  patterns stay unchanged. The bounded model and engine comparisons live in
  `ir/lean/pattern_projection` and `pattern_projection_test.go`.
- Prepare actual occurrence, codec and physical layout plans in
  `http/codegen/internal/representation` before sharing schema components.
  Built-in HTTP dispatch belongs to `internal/httpcodec`; SSE classification
  follows the emitted field type. Media labels alone do not establish codecs.
  `internal/byteschema` intersects alias bounds and projects the effective
  interval into checked base64 constraints. Complete representation schemas
  belong to the IR registry; renderers must not repair their constraints or
  identity. Schema-only preparation queries captured structure without resolving
  enum/default values or consuming example synthesis. Preserve component
  annotation ownership separately from representation-specific schema identity.
  Required defaults/enums retain checked declared values when the target codec
  is text, raw or custom, regardless of whether source resolution was builtin.
  Preserve the explicit Unsupported projection and known builtin sibling checks;
  retaining an annotation never proves custom codec output.
- Security component allocation belongs to the document IR. Identify a binding
  by authored scheme, kind, HTTP location, and credential name; canonicalize
  header case. Reserve authored names before allocating sorted binding variants,
  and project operation requirements through that registry. Keep API defaults,
  session-cookie names, AND/OR composition, OAuth scopes, and OpenAPI 3.2 external
  scheme URIs consistent. Do not change shared `SchemeExpr.Hash` for this purpose.
  Reject path credentials and OAuth2 mappings outside Authorization during
  OpenAPI generation; preserve their HTTP transport support and honor exclusions.
- Keep `http/codegen/openapi` limited to the active schema/document model and
  shared renderer helpers. Schema analysis state is per-render state owned by
  `internal/ir`; do not reintroduce the legacy JSON Hyper-Schema generator,
  package-global definitions, or compatibility aliases for those APIs.
- OpenAPI JSON uses Go 1.27 `encoding/json/v2` with deterministic ordering.
  Preserve two-space indentation, the final newline added by `codegen.File`,
  and configured prefix/indent behavior.
- Keep document identities at `internal/ir/document_identity.go`. Validate
  source operation claims before insertion into path maps, and final assembled
  operations after file-server and custom-method projection. Path templates
  ignore parameter names but retain static suffixes; exact method/path slots
  and nonempty operation IDs must be unique. For 3.2 media components, compare
  complete deterministic projected values before replacing inline values with
  references. Equal explicit claims may share; conflicting claims must fail.
- Project effective length bounds by the concrete wire value domain in the IR:
  strings use `minLength`/`maxLength`, arrays use `minItems`/`maxItems`, and maps
  use `minProperties`/`maxProperties`. Named and aliased maps retain their
  effective bounds. Bytes continue through the existing decoded-length and
  base64 representation owner rather than the generic string-length path.
- Primitive schema rendering and canonical fingerprints share
  `primitiveSchemaTypeFormat`; keep signedness and width decisions there.
  UInt32 uses `uint32`, and UInt64/native UInt use `uint64` under the existing
  native-width annotation convention. Preserve authored numeric bounds;
  format annotations do not replace runtime or JSON Schema assertions.
- All Loom-owned runtime, generator, test, fixture, and example JSON uses Go
  1.27 `encoding/json/v2` and `encoding/json/jsontext`. Generated code must use
  the same packages. The sole native-codec interoperability boundary is
  `execution/selvedge/workflow_encoding.go`: Selvedge owns its durable input
  bytes and marshaler semantics. Keep native marshaling, fixed-point validation
  and raw-input conversion there; all other Loom JSON remains v2.
- OpenAPI output defaults to both canonical files. API metadata may select JSON
  or YAML alone; `codegen.File.RemovePaths` must remove only the stale sibling
  in the generator's deterministic post-write phase.
- Seed synthesized examples from stable schema and occurrence identity. Do not
  consume a shared traversal sequence that lets unrelated design changes
  perturb output. API-level example omission must retain explicitly authored
  examples in both JSON and YAML without mutating the evaluated design.
- Collection example synthesis uses logical Go representations, independently of
  custom physical map-key admission. `expr.toReflectType` returns nil for an
  unrepresentable container, including nested collections; callers omit that
  automatic example. Ordinary and length-constrained maps share candidate
  construction and check dynamic interface-key comparability before insertion.
  Preserve authored examples and representable recursive placeholders; never
  reject a valid custom key merely because no automatic example can be built.
- Exact numeric meaning belongs to `internal/exactnum`. Native constants use
  inline coefficient/exponent storage; promotion and checked reconstruction must
  preserve keys, text, bounds and admitted values. Never round or wrap to retain
  compact storage, or add a global constant cache. Keep independent arithmetic
  oracles and `internal/exactnum/tla/compact` aligned with representation changes.
- `generator.planArtifacts` owns lexical path/removal admission, ordered merge
  and reserved-manifest rejection before effects. Its renderer clears only its
  private references, bounds active jobs and joins started work on failure;
  return the earliest failing plan index, never completion-order diagnostics.
  Keep `codegen/generator/tla/render_scheduler` aligned with scheduler and callback
  tests. Whole-file plugins remain a barrier; worker bounds are not byte bounds.
- Read-only mapped field queries belong to `expr.ObjectFields`: capture scalar
  facts once per stable object pass, preserve mapped order/selection and discard
  no original policy claims. Never deep-copy descendants for required/default or
  pointer queries. Mutable mappings keep fresh facts; do not cache their exposed
  attributes. Raw and captured service layouts share one storage-policy owner.
  Transform matching borrows original selected children through its private
  transformFields view for one stable walk. Keep discovery and emission on those
  same occurrences; do not build a deep mutable mapping and discard its children.
  Resolve inherited defaults on the selected child with `EffectiveDefault`;
  looking up its raw key again can select the wrong duplicate occurrence.
  Keep `expr/tla/field_facts` and query allocation/selection controls aligned.
- Builtin compilation shares `service.SemanticData` after preparation plugins.
  Keep captured method values independent of backend Go naming and mutable
  example records. Different sampling policies require distinct synthesis scopes;
  sharing occurrences must not change documentation examples or suppression.
  See `codegen/service/SEMANTICS.md` and its bounded ownership model.
- HTTP normalization owns one detached mutable output and one immutable input
  capture. Carry corresponding occurrences through lowering and query their
  effective constraints; never recapture each output subtree or cache mutable
  inputs across calls. Preserve edge-local overrides alongside named-declaration
  recursion stopping. Keep the transportir normalization model, depth-allocation
  regression and shared/recursive alias controls aligned.
- Target capture is distinct from projection policy. `ValuePlanRequest.Target`
  captures mutable state now; `TargetOccurrence` reuses an immutable capture in
  the same context. Never supply both or cache mutable attributes by pointer.
  Normalize source ancestry during capture; policy pointer fields are location
  identities, not live provenance. HTTP final-layout schema, anchor and example
  plans share that target capture while keeping visibility and codec policies
  independent. See `codegen/COMPILATION.md` and `expr/tla/target_capture`.
- HTTP projection contexts share `codegen.TypeLayouts`, captured once after
  service layout allocation. Keep all changed local facts detached, including
  recorded false and sibling-only overrides; reachable-only filtering loses
  future contributor publication context. All named layout readers resolve
  occurrence maps before the immutable registry. Stream schema preparation
  reuses the schema service registry. Contributor identities retain a deterministic
  fingerprint of complete layout facts rather than serializing the registry per
  target. Internal key bytes may change; emitted contracts must not. Keep the bounded model and regressions under
  `http/codegen/internal/representation/tla/layout_capture` aligned.
- Prepare schema media slots in one body-local capture scope, grouped by actual
  codec, SSE mapping, documentary role and semantic context. Share immutable
  target/policy capture only; each slot keeps fresh plans, projection/effect
  caches and example attachments. Never retain that cache across mutable body
  preparations. Runtime targets need separate example authority only when a
  root authored example can replace the service source; schema and explicit
  documentation targets retain their annotation/example captures.
- Use `ValuePlan.OccurrenceForTarget` for unique semantic-owner queries; do not
  reconstruct associations with backend tree searches. It scopes exact inverse
  associations to structural reachability and retains pair-local precedence.
  Ordered alias lookup has a different first-match contract. Query captured
  scalar metadata with `MetaLast`/`IsInlineHTTPBody`; request `Attribute()` only
  when an owned mutable graph is needed. See `expr/tla/association_query`.
- Semantic memo tables follow immutable key owners: source snapshots own
  resolutions, capture graphs own synthesis, and plan graphs own projections.
  The context synchronizes access without rooting every temporary owner. Plan
  copies/subplans share pending publication and completed results; never evict
  or replay custom codecs to reclaim storage. Authored-example provenance remains
  context-owned. Keep `expr/tla/memo_lifetime` and GC/race/panic controls aligned;
  reachability eligibility does not promise collection timing or lower peak RSS.
- Checked OpenAPI fingerprints retain one semantic input capture and mandatory
  representation admission. Traverse captured children; build independent plans
  only for actual annotation values. Keep encoding copies separate from policy
  origin tokens, and capture semantic overlays as new inputs. Do not bypass plan
  admission, collapse ambiguous associations or merge custom codec attempts.
  Preserve raw/checked hash bytes and the finalized-shape precondition. Keep
  `http/codegen/openapi/internal/ir/tla/fingerprint_input` and recorded hashes,
  codec-count and depth-growth controls aligned.
- Prepare builtin OpenAPI examples in `internal/representation` from retained
  `ValueContext` selection and synthesis results. Preserve ordered authored
  groups, metadata, explicit nulls, precision and selected union branches.
  Project those results through documentation plans; consumers must not sample
  again or infer a branch from the projected value. `DeclaredJSONValue` retains
  declared bytes and is distinct from target JSON output. The bounded model in
  `internal/ir/tla/nested_union_examples` checks selection ownership.
- Select untagged example branches against one shared normalized JSON value, while
  retaining the typed value for projection and final encoding. In particular,
  coerced `[]byte` fields must be matched as base64 strings without replacing
  the intermediate input or encoding it twice. Compare enum constraints using
  the same projected values emitted in the schema. Ambiguous wire shapes
  remain omitted. Never reinterpret typed bytes separately for a competing
  string branch; `internal/ir/tla/byte_examples` records that counterexample.
- Schema example analysis retains the complete prepared authored group in order.
  Carry plural values through component annotation snapshots, nullable wrappers,
  async overlays, schema identity and rendering. Emit `examples` instead of
  `example` when a plural group survives projection; never wrap schema values
  in media-level Example Objects. Keep the schema-examples model and import
  round-trip coverage aligned.
  Importer example membership is one final-graph phase:
  `analyzer.retainMemberExamples` runs after components, operations, oneOf
  sibling checks and constructor promotion, before selection pruning. Reading
  admits decoding, literals and metadata only and binds each example to its
  authored owner schema (`exampleSource.owner`) plus its path. Normalization
  copies keep that binding; a retained example must match its owner and the
  schema that renders it. The matcher conjoins local assertions, `Ref`,
  `Bases` and exact-one `oneOf` over `Document.Components.Schemas`; missing
  targets never match. It also returns the object members those contributors
  evaluated, so `UnionClosed` admits only members evaluated by the matching
  branch; `TestExampleMembershipClosureProfiles` holds it to the existing
  closure profiles. Keep the example-membership model aligned.
  Import carries schema/media provenance through `openapi:example:scope`;
  select each scope's group and representative before rendering. An entirely
  excluded group suppresses synthesis. Apply examples by replacement so repeated
  nullable-overlay visits cannot append the same group twice.

- The IR analyzer consumes prepared examples for bodies, nested parameters,
  response headers and async messages. Track the captured example position
  separately from structural schema authority: a neutral reusable schema can
  still own examples. Rebuilding a target plan invalidates its node-keyed
  attachments; reprepare them from retained source results without resampling.
  Documentation plans use JSON observation semantics while runtime plans keep
  their actual codecs. Preserve node-specific custom and SSE policies.
  `WithExampleValue` explicitly selects custom projection over original raw
  values; a nil projector uses retained declared values, including byte slices.
  The models in `expr/tla/schema_declaration` record these ownership boundaries.
- Treat stable schema names, canonical `operationId`, explicitly authored
  component names, and extension output as public framework contracts.
  Automatic request-body, parameter and header reuse compares complete contents,
  including retained examples. Response reuse is owned by `responseKeys` in the
  IR: compare status, explicit component name and complete shape, excluding only
  a present top-level description. Carry that description on `ResponseRef` and
  give the shared component neutral status text. Keep omitted-description policy
  and its 3.1 fallback together. Automatic names must not depend on error text;
  JSON/YAML codecs preserve absent versus empty description overrides. Different examples may prevent reuse
  and leave equivalent definitions inline; do not resample or discard examples
  to retain automatic references. Schema reuse remains separate. Compare
  downstream generated clients when changing this document structure.
- Canonical JSON member names for authored map keys come from
  `internal/jsonkey`. Expression examples and OpenAPI defaults share this
  conversion so integer widths, named scalar keys, and floating-point keys
  keep the same representation. Apply it recursively through default maps
  and arrays without changing byte-slice JSON encoding. Preserve custom JSON
  and text encoders, including pointer methods; the JSON library owns their
  representation and fallback behavior.
- An `Extensions map[string]any` field is tagged `json:"-" yaml:"-"`, so the type
  that declares it must also implement `MarshalJSON` and `MarshalYAML` through
  `openapi.MarshalJSON` and `openapi.MarshalYAML` with a `_Type` alias. A type
  without that pair accepts extensions and drops them at serialization.
- A scoped extension metadata key such as `openapi:<scope>:extension:<x-name>`
  needs a reader at the scope that emits it. Adding the writer alone leaves the
  metadata dead. Cover every scope in the semantic import round trip rather than
  in renderer unit tests alone.

The public feature inventory and metadata usage belong in
`docs/dsl-reference.md` and the consumer `loom` skill. Internal constructor,
filter, and serialization rules belong here.

## OpenAPI Importer Invariants

- `descriptionResolver` owns document loading, URI identities and typed grammar
  edges. Internal document keys are separate from URI bases; load a supplied
  source before resolving an alias so conflicting identities cannot disappear.
  `descriptionBundler` alone assigns raw component keys, relocates numeric source
  tokens and provenance, and records blocked occurrences. Selection follows that
  grammar graph as well as normalized references, including examples and schemes.
  `allocateDesignNames` reserves the complete authored inventory before introduced
  declarations (including local nested promotions) across types, schema/scheme variables and error clones. Rendering
  consumes that inventory without mutating its input. Keep discriminator edge
  outcomes available for #1005 and description-graph extensions for #962; resolving
  an edge does not grant admission to an otherwise unsupported construct.
  Reference depth counts strongly connected groups on the target-containment
  graph. Keep the iterative SCC and topological passes bounded by that graph;
  never enumerate simple paths inside cycles. Path Item cycles remain rejected.
  Source syntax admission rejects duplicate explicit mapping keys before merge
  canonicalization. Retain external document dialects until the grammar owner
  determines whether a target contains schemas; attach a blocker to that
  occurrence instead of discarding the dialect or rejecting schema-free targets.
  Preserve legal merge overrides and keep literal example data outside grammar
  traversal.
  Schema target admission uses that same grammar's actual Schema positions,
  including nested alternatives/properties and inline response schemas, for both
  ordinary references and mapping edges. Both use canonical component promotion
  for non-component targets, including local ones; preserve the authored source
  identity and do not invent implicit mapping names. Do not admit dictionaries or literal
  data by their object shape. Retain `Operation.sourcePath` at discovery;
  source closure, security and diagnostic filtering never derive it from a wire
  method. Selected and partial candidates share effective security relevance.
  Project detached public diagnostics, provenance and source errors only after
  exact internal lookup; never use redacted keys for matching. Origin attachment
  compares full document/pointer identity, including locally moved Path Items,
  after all planner diagnostics have joined the final collection. Pointer tokens,
  typed URI values and prose have separate boundaries before one userinfo
  redaction primitive. Never infer URI type from a scheme-looking quoted prefix.
  Generic keys/tokens remain text; grammar-owned URI keys and authored URI metadata
  provide whole-value context. Validate source syntax/version before external
  loading and before library formatting; retain raw key identity through alias
  and merge classification. Grammar collections and canonicalization share ordered
  effective YAML members; do not traverse only raw collection children. Rejected
  `--document` composites return a safe reason without echoing the argument. Preserve
  literal local paths and unrelated nonsecret segments and trailing text.
  Keep the resolver models and direct/generated regressions aligned.

- `analyzer.schemaValueDomain` owns type/nullability/membership intersection
  before defaults and rendering. Preserve authored enum presence, including an
  empty list, and retain blocking domain diagnostics in Schema for the shared
  Analyze/Render planner. Classify numeric members from original exact tokens
  before carrier conversion; exclude source-invalid members and reject included
  members that cannot retain their value. A copied inner composition enum is not
  a newly authored outer assertion. Keep the schema-normalization model and
  inline/reference/collection roundtrips aligned; do not repair consumers with
  independent null filtering or nullable toggles.

- Plan imported credentials once by physical wire slot, decoding codec and
  credential component. Payload attributes and HTTP mappings consume the same
  allocation; retain every scheme role and AND/OR requirement. Reject unequal
  per-scheme scopes within one conjunction rather than widening them. Partial
  operation projection retains root security only while a retained operation
  inherits it. Keep the credential model and actual import/auth tests aligned.

- `classifyObject` and `objectNeedsName` own imported object carriers and
  constructor roles. The existing preparation traversal promotes closed empty
  fields and structured map values before name/reference planning; root request,
  parameter, response and header roles must match their actual DSL constructors.
  Preserve array/union promotion policy. The shared planner rejects unprepared
  direct Documents at those same roles; Render remains nonmutating. Never discard
  an implicit object flag in MapOf or let an empty Attribute callback become
  String. Untagged-union admission and raw-form selection consume the same
  carrier classification. Keep normalization models and bounded field/map/root/
  nullability/name controls aligned. URL location admission remains separate.

- `documentPlanner.admitParameter` and `parameterCodec` own imported binding admission by
  location, for request parameters and response headers. Its reference-resolved
  shape adapter retains scalar domains, scalar members and record/map identity.
  Decode component names through the canonical JSON Pointer helper, retaining
  cycle protection. Normalize OpenAPI defaults before `httpencoding.Resolve`,
  retain explicit Encoding Object flags, and check sibling namespaces including
  credentials and each media branch. Text Any is unsupported; JSON content and
  raw-form delegation retain their separate contracts.
  Analyze and direct Render must share this owner, including selected operations.

- `openapiimport.renderer.schemaAnnotations` owns schema documentation separately
  from constructor shape and value validation. Every schema block and nested
  collection element consumes it. Parameter/header attributes carry their outer
  Description separately from `openapi:description:schema`; the shared IR
  `preparedLocationSchema` applies that explicit schema annotation only to a
  detached result. Do not overwrite outer descriptions, mutate prepared schema
  caches or duplicate annotation rules in version renderers. Keep reference
  occurrence/base, Title and parameter-reference override controls aligned.

- `openapiimport.uniqueName` owns case-folded emitted-name occupancy for schema,
  operation, security, transport-field and error-clone allocations. Claim actual
  suffix candidates as well as bases; deterministic first-claim order remains
  authoritative. Callers consume allocated identities while retaining original
  component and wire names. Do not add consumer-local suffix workarounds or
  broaden this into fixed-property name planning. Keep the name-occupancy model
  and direct consumer/generated checks aligned.

- Plan imported schema references once after component promotion and final error
  declaration allocation in `internal/openapiimport`. Retain declaration owner
  and source-path occurrence identity; resolve source component names separately
  from allocated Go names. Only eligible occurrences in a cyclic component become
  exact DSL-name lookups. Concrete constructor edges remain concrete, and residual
  initializer cycles receive a blocking subset diagnostic. Child renderers consume
  the same frozen plan. Keep the schema-reference models and direct/generated
  graph checks aligned with constructor behavior and metadata preservation.

- `internal/openapiref.Name` owns local component reference identity for import,
  OpenAPI IR and v3 cleanup. Decode URI fragments exactly once before validating
  and decoding JSON Pointer tokens with `encoding/json/jsontext.Pointer`.
  Pass raw references, including from discriminator admission; never predecode
  or repeat prefix-only parsing in consumers. Component-name admission remains
  separate from pointer syntax. Diagnostic owner paths are already JSON Pointers,
  not URI references; an invalid diagnostic path must retain its blocker during
  selection. Keep reference graph traversal independent of spelling normalization.
- Keep a field-level grammar ledger for each OpenAPI object the importer reads.
  Classify every parser field as preserved, conditional, lossy, rejected, or
  parser-only, and name the test or diagnostic that proves the classification.
- Compare that parser ledger with the fixed fields in the official OpenAPI 3.0,
  3.1, and 3.2 schemas. Add a raw-source guard when the standard defines a field
  that the parser does not expose.
- Guard version-specific fields even when the parser exposes their union for
  every version. Reject a 3.2-only field in a 3.0 or 3.1 document before render.
- Treat the OpenAPI 3.1 and 3.2 Schema Object as an open vocabulary at the
  parser boundary. Preserve JSON-compatible `x-*` extensions. Reject unknown
  non-`x-*` keywords unless Loom explicitly supports and tests them.
- Keep the canonical JSON and YAML fixtures in parity. Add every strict,
  cross-boundary construct to both fixtures.
- Test a newly supported schema construct in every legal component and
  operation location. Test shared response and naming policies as matrices,
  not only through the issue specimen that exposed the gap.
- Use the [bounded OpenAPI validation ledger](references/openapi-validation.md)
  to distinguish instance semantics, runtime behavior, compilation, structural
  linting and independent-process determinism.
- A strict import must render and evaluate. Forward generation must complete,
  and the generated Go code must compile. The generated OpenAPI contract must
  preserve the accepted source semantics.
- Keep an exporter-symmetry fixture for constructs that Loom emits and imports.
  Import the fixture, compile the service, regenerate OpenAPI, and compare the
  semantic contracts. Add each new inverse mapping to this fixture. If an
  exporter shape cannot round-trip, record and test the explicit rejection.
- CLI import round-trip comparison owns generated-reference normalization in
  test support. Preserve exact numeric tokens and literal values; rewrite only
  actual schema positions, then keep strict analysis as the admission gate.
  Resolve detached occurrences against a retained component registry, preserve
  local annotations and constraints, and prune only unreferenced generated
  targets after all occurrences resolve. Reject ambiguous overlaps instead of
  erasing differences. This adapter does not expand public importer grammar.
  Keep the comparison model and changed-generated-example controls aligned.
- Add each accepted response shape to an import-to-generation contract test.
  Schema-less errors use a concrete non-default error type and an explicit HTTP
  `Body(Empty)` mapping. This prevents synthesized default error headers. Never
  render `Error(name, Empty)`.
- Plan imported request bodies explicitly as raw, direct typed payloads, or
  selected-body envelopes. Schema-valued dynamic form maps use direct map
  payloads when body-only, selected `Body(...)` attributes when transport
  fields coexist, and captured entry codecs for multi-media form variants.
  Optional single-media multipart maps retain their raw contract; multipart
  union and multi-media roots require objects.
- The shared import planner resolves cookie occurrences through the parameter
  codec owner, including supported styled collections and untagged alternatives.
  Unsupported shapes fail with a location-specific diagnostic before rendering.
- Parameter reference descriptions retain occurrence presence separately from
  the resolved component. Resolve by copying the parameter value and applying
  the override; never mutate the component or infer presence from nonempty text.
- Security-scheme import resolves descriptions along local component alias
  chains from the authored reference occurrences. In OpenAPI 3.1+, a present
  description, including an empty string, overrides the target's effective value;
  an absent description inherits it. Apply the result to the detached named
  scheme without mutating its target. OpenAPI 3.0 reference siblings stay ignored.
- Generated HTTP request code currently reserves the local name `body`. Until
  function-local names have an independent allocator, fail an imported
  request-body operation closed when a parameter or security field Goifies to
  `body`; never emit code known not to compile.
- Retain supported source values in the normalized import model before
  rendering. A diagnostic-only path cannot recover discarded values later.
- Preserve `byte` and `binary` string formats as separate OpenAPI contracts.
  Both formats use Loom `Bytes`. The rendered design must retain either explicit
  format in metadata instead of relying on an inferred Bytes schema format.
- Scope diagnostics by their JSON Pointer and owning layer, not by diagnostic
  code alone. The same code can identify a root omission or an operation
  blocker.
- Split safe document omissions before per-operation filtering. Root metadata
  must not make every operation fail during `--skip-unrenderable`.
- Apply component-closure filtering independently from document and operation
  filtering. Referenced component diagnostics must stay with their consumers.
  The shared component pruner retains each selected operation tag's transitive
  parent closure, including ancestor metadata, in source order. Selection and
  partial import must use that same closure; traversal must terminate on missing
  or cyclic source parents.
- OpenAPI tag metadata uses the shared `internal/openapimeta` key parser and
  builders. Names containing colons use the unpadded Base64URL `openapi:tag-id:`
  form; ordinary names retain `openapi:tag:` spelling. Import and export share
  this identity contract. Reject malformed keys or value arity at generation
  admission, and preserve complete tag extension names and literal percent signs.
- Copy a shared normalized schema before adding request or response metadata.
  Do not mutate a component schema while rendering one media type.
- Classify a schema as unconstrained only when it has no type and no retained
  assertions or applicators. Map that state to `Any`; do not infer `Any` from a
  missing type alone, because typeless constraints must continue to fail
  closed.
- Retain boolean schema values, authored type unions and the legacy `nullable`
  keyword until the shared import planner admits them. Reject false schemas,
  typeless properties and modern uses of `nullable`; do not infer an object
  assertion or apply OpenAPI 3.0 nullability in a modern dialect. Visit inline
  properties, array items, map values and union branches before rendering.
- Collapse a nullable composition only when its null branch is bare. Constraints
  and annotations on that branch must not disappear during normalization.
- Normalize `anyOf: [{}, {type: "null"}]` to unconstrained `Any`. The empty
  schema already accepts null, so the explicit null branch adds no contract
  semantics and must not force a nullable wrapper.
- Normalize supported `oneOf` branches by their admitted value domains, preserving
  null multiplicity, local assertions and source encoding facts. Primitive and
  Any roots, aliases, arrays, string-keyed maps, named objects and nested untagged
  unions share the recursive grammar. Promote inline object shapes where a
  concrete declaration is required; retain inline scalar and collection branches.
  Overlap is legal and rejected per ambiguous value, not by branch-pair admission.
  Transport codecs own each location's narrower wire grammar; gRPC and opaque
  codec restrictions remain independent. `expr.ValuePlan.JSONShape` lowers
  effective predicates. `codegen/unionjson` projects service or HTTP layouts and
  renders typed adapters; `internal/unionmatch.Select` owns independent schema
  and decoder counts through the JSON and text entry points. Apply occurrence
  closure after unique selection, using evaluated members rather than declared
  property names alone. Keep the import normalization/null models aligned.
  Lower nested alternatives into `JSONShape.Branches`, traverse their member
  policies and preserve exact-one matching at every level. Only internal typed
  union contract mismatches become ordinary failed decoder candidates; malformed
  descriptions, evaluator errors and opaque codec failures stay fatal. Reject
  descriptor cycles that revisit a wire value without consuming a member or
  collection element, while retaining recursive object/collection compositions. Lower map values through
  `JSONShape.Child`, preserve entry-count rules on named map occurrences, and
  visit map values when projecting member spelling, visibility and closed-object
  policy. Emit named map validators alongside object/array validators. Current
  map schemas constrain values; do not add key-schema semantics here.
  Independently require unique schema and actual Go matches with the same identity
  in both directions. Do not use numeric widths as schema discriminators, select
  the first successful branch, or mutate a destination before matching succeeds.
  Preserve API-level closed-object policy in the HTTP schema projection. See the
  [matching design](../../../codegen/unionjson/README.md) and its bounded model.
  Retained singleton oneOf occurrences use the function constructor, keeping
  union closure separate from branch openness. Shared exact-one matching and
  JSONShape descriptors accept nonempty branch sets, including one branch, while
  rejecting empty configurations. The compact `OneOf(type, type, ...)` API
  retains its two-argument requirement. Render constructor tagging from the
  schema/media representation owner; never invent an alternative or discard
  closure to satisfy constructor syntax. Keep singleton model profiles and the
  maintained importer closure oracle aligned.
  The exact two-alternative nullable `anyOf: [value, null]` normalizer admits
  already-normalized OneOf values, retaining their complete branch grammar and
  closure before adding occurrence nullability. A missing direct Type/Ref does
  not make such a value unsupported. General anyOf and unsupported typeless
  compositions remain rejected; keep nullable-wrapper reimport controls aligned.

- Normalize a scalar JSON Schema `const` without a sibling `enum` to a
  one-member Loom enum. Keep structured constants and combined `const` plus
  `enum` schemas rejected.
- Preserve canonical named aliases as OpenAPI components, including aliases of
  `Any`. Preserve the exact source component key even when multiple keys map to
  the same Go identifier. Canonical component identity takes precedence over
  ordinary primitive alias inlining.
- Preserve schema titles as first-class attribute annotations through import,
  attribute duplication, nullable wrapping, shared IR analysis, and rendering.
- Represent unconstrained payload and object fields with explicit presence so
  required JSON `null` is not mistaken for absence. An unconstrained error
  schema needs a concrete error envelope; only the envelope's root user type
  may receive generated error methods.
- Make every response-rendering branch honor `hasSchemaBlock`. Primitive and
  referenced-type shortcuts must not discard examples, defaults, or metadata.
- Preserve numeric-bound and compatible scalar-default siblings on a
  single-reference `allOf` as occurrence constraints over the canonical
  component. The importer emits `openapi:allOf:reference` metadata so
  regeneration retains the reference in `allOf`; other contract siblings
  remain unsupported until Loom can preserve them without flattening.
- Keep method-level error identities collision-safe across operations. Two
  responses with the same HTTP status must not share a generated error type
  when their schemas belong to different operation contracts.
- `classifyOperationResponses` (`internal/openapiimport/plan_responses.go`) is the
  one operation response plan. It parses keys with `expr.ParseOpenAPIStatusKey`
  and assigns success, error, informational, SSE-handshake and body-mode roles
  before name allocation. Planning, naming and rendering consume that plan; never
  reclassify in a renderer. Exact-200 file ownership excludes every class key.
  `analyzer.sseResponse` alone consumes the OpenAPI 3.2 `itemSchema` event
  envelope. Only its `contentSchema` enters ordinary schema analysis. Generic
  admission keeps rejecting content keywords elsewhere. The grammar ledger records
  `Codes`/`Default` and `ItemSchema` as conditional.
- For a newly supported import construct, cover analysis, rendered source, DSL
  evaluation, and regenerated contract shape. Keep unsupported variants as
  source-specific diagnostics.
- Keep OpenAPI evolution policy outside Loom's module graph. Consumers own
  oasdiff versions, severity overrides, and ignores. Loom documentation can
  provide a pinned external workflow.

## Transport Invariants

- `http.negotiatedResponseEncoder` publishes `Vary: Accept` before response
  commitment for every negotiated representation, including absent/unsupported
  Accept JSON fallbacks. Reuse `writeVary` to preserve existing dimensions and
  deduplicate tokens; explicit content-type and service-selected media variants
  do not negotiate. Keep `http/tla/response_negotiation` and direct/generated
  header regressions aligned.

- `RequestMetadataPolicy` owns forwarding trust. Verify the direct peer, then
  walk raw `X-Forwarded-For` header lines and comma entries right to left.
  Invalid or empty entries terminate with direct-peer fallback; never filter
  entries before selection or reinterpret headers in logging/security consumers.
  Host/proto select the final comma entry of the final header line, never the
  first line returned by Header.Get. An empty or rejected final value retains
  the original host/scheme instead of looking farther left.
  Keep `http/tla/forwarded_client` aligned with metadata, accessor and log tests.

- HTTP error response analysis retains the selected `Body` field in
  `ResponseData.ResultAttr`. Resolve its Go selector through `selectedServiceField`.
  Client constructor field and pointer metadata follow the conversion's native
  target, using the shared selected-field and response-pointer owners. The
  built-in problem adapter returns a complete native error even when its wire
  input selects one public member; never wrap that result into the wire member.
  The shared response renderer consumes the wire selection when
  no body constructor is needed; explicit object bodies keep their constructor.
  `TestErrorBodyProjectionGenerated` covers exact wire bytes and typed client
  reconstruction, including raw JSON precision, renamed fields and pointers.

- Built-in HTTP errors have a public `ProblemResponse` representation distinct
  from `ServiceError` and from the selected transport body. The package-private
  `problemRepresentation` and `responseBodySource` owners select the source before
  generic body projection. Body, header and cookie fields read the same public
  document; client reconstruction uses shared transforms and field assignments
  before `ProblemErrorFromBody`, which consumes that complete document. The shared
  runtime document and `expr.ErrorResult` carry required Timeout/Temporary/Fault
  booleans, including false. Never infer them from status/code. Explicitly pruned
  objects omit unselected properties; scalar/empty bodies retain automatic
  headers. Keep the [property model](../../../http/tla/problem_properties/README.md)
  aligned with full/selected/mapped HTTP/JSON-RPC and unchanged gRPC controls.
  Keep complete, pruned, scalar and empty bodies
  on this path, and pass the whole error to custom formatters. The projection
  model and generated wire tests cover representation and member availability.

- `expr.HTTPEndpointExpr.validateResponses` owns the unique untagged application
  response requirement in Tag mode. Generators must not discard ambiguous authored responses;
  transport and OpenAPI analysis consume the same validated expression set.
  `transportir.buildResponse` stably places tagged alternatives before the
  default; renderers consume that order without reordering or swapping entries.
  The [response-order model](../../../http/codegen/internal/transportir/tla/response_order/README.md)
  checks priority preservation and selection; generated wire tests check Go.

- `expr.HTTPStatusSelector` is the one status selector owner:
  `HTTPResponseExpr.Status` has no parallel concrete status field.
  `ParseOpenAPIStatusKey`, `OpenAPIKey`, phases, final and informational
  selection, and runtime domains live in `expr/http_status_selector.go`.
  `http/status_selector.go` is the dependency-neutral runtime copy (`StatusSelector`,
  `SelectFinal`, `SelectInformational`, `FinalStatusDomain`, `CheckFinalStatus`)
  used by generated code and `ResponseContractCase.Selector`/`Domain`;
  `TestStatusSelectorMatchesExpr` keeps them equal. Never reimplement precedence
  in a generator, importer or exporter.
- `HTTPEndpointExpr.validateResponseSelection` owns key ownership, Tag/status/
  error-only mode, `StatusField` admission (source, competing mappings, views,
  domain intersection), SSE handshake carrier identity, `NoSuccessResponse` and
  `Informational` rules. The status location belongs to the response-owned
  binding plan, never the request `ensureWireBindings` plan. Constructors assign
  the status through the shared constructor contract, after body, header and
  cookie inputs and before validation. A class or fallback built-in Problem error needs
  real native status storage; `ProblemResponse.Status` never qualifies.
- `http.ExchangeWriter` is the per-request interim/final owner, obtained from
  `HandlerLifecycle` or `ExchangeFromContext`. `Send` snapshots, replaces and
  restores the header map under its mutex. Every final start calls
  `BeginFinal(FinalKind)` before reading or preparing final headers: result,
  error, SSE open, upgrade, file, raw and redirect. `CaptureResponse` remains the
  physical-commit owner. Generated `Send<Method><Name>` emitters validate the
  declared domain and headers, then call `Send`; they add no second budget.
- `http.ObserveInformational` is the per-`Do` client admission owner. The
  generated request path builds the full declared observer slice from context
  options and calls it once per `Do`; it installs no hook when every callback is
  nil. Budgets reset at `GotFirstResponseByte` only. The first Loom error is
  stored before cancellation and never cleared. The golang/go#76669
  cancellation workaround is removed when
  `TestHTTPTraceComposeDiscardsNewHookError` fails on a toolchain bump.
- `SSEStreamWriter` owns SSE terminal state and handshake publication. Generated
  `SetResponse` calls `SetHandshake`; the shared `ResponseMetadata` owner seals
  metadata for SSE open and for the unary discard adapter of typed mixed methods.
  `FinalizeSuccess` is successful publication, used by generated nil returns and
  by `Close` with the request context. `Suppress` is the JSON-RPC notification
  path. `End` stays cleanup-only and panic-preserving. `ClaimFailure` stays the
  failure transition. Wrappers hold no terminal state. JSON event decoding goes
  through `SSEEventResponse`; generated SSE clients select the final key, then
  require the `mime.ParseMediaType` essence `text/event-stream` before stream
  construction.
- Typed mixed `Result`+`StreamingResult` methods return one client carrier,
  `<Method>ResponseData{Result, Metadata}`, through the shared client-return and
  interceptor owners. JSON-RPC and gRPC keep their admission rules; no transport
  fabricates HTTP metadata.

- Length diagnostics receive only field identity, actual length, bound and
  comparison direction. `pkg.InvalidLengthError` owns their diagnostic contract;
  `codegen.renderLengthValidation` supplies these facts without passing rejected
  values. Keep classification, field metadata and the safe-message remedy intact.

- `pkg.MergeErrors` owns immutable accumulation of related validation errors.
  For two nonnil inputs it snapshots service fields and flattened original
  contributions, including Field and Remedy, while retaining original error
  causes. Nil is the identity. `History` snapshots on every read;
  `WithErrorHistory` is an explicit mutating setter that snapshots its inputs.
  Keep the ownership model in `pkg/tla/error_ownership` aligned with direct
  runtime tests and protobuf history round trips. Independent joined failures
  require aggregate transport classification, not validation-merge heuristics.

- Response-contract manifests classify unary HTTP, supported multipart, SSE,
  and plain HTTP WebSocket success cases explicitly. Multipart cases expose flat primitive and bytes
  parts from prepared transport data. Multipart SSE combinations remain an
  explicit limitation. Applications own codecs and fixtures.
  SSE cases own handshake, message, field-mapping, projection event type, and
  terminal-completion metadata. Declared pre-stream errors stay unary HTTP cases
  with the same stable case IDs.
- WebSocket cases own the `101` handshake headers, stream direction, inbound
  and outbound message types, and terminal behavior. Declared pre-upgrade
  errors stay unary HTTP cases with the same stable case IDs.
- gRPC response-contract cases own status codes, protobuf success messages,
  typed status details, and required header and trailer metadata. Unary and
  server-streaming cases are supported. A successful server stream terminates
  with clean EOF. Client-streaming and bidirectional completion contracts stay
  explicit generation limitations.
- gRPC CLI message examples consume the service's retained semantic example.
  Protobuf mapping owns field names, oneof allocation and message wrappers;
  it must not synthesize values or reselect union branches. Preserve omitted
  authored members. Diagnose and omit an unusable hint while keeping the
  command available; never advertise an unavailable example as JSON `null`.
- JSON-RPC response-contract cases own success result types, declared error
  codes, typed error-data names, and ID-less notification suppression. Unary
  and server-SSE cases are supported. Server-SSE requests with an ID retain a
  final response. ID-less streams suppress it. Other streaming completion
  shapes stay explicit generation limitations.
- JSON-RPC WebSocket params use the request-body declarations. Shared HTTP
  analysis must not also build or collect HTTP streaming-body declarations or
  initializers for these endpoints. Preserve the live params, result and error
  types, and ordinary HTTP WebSocket streaming bodies.
- Viewed JSON-RPC WebSocket and SSE method streams select a view with
  `SetView`, unless the design fixes it. Connection-level sends and WebSocket
  streaming-payload methods that return one result use the fixed or default
  view. When generation knows the view, emit only its body constructor;
  retain runtime selection for dynamic method streams.
- `service.StreamData` owns client operation names, contextual variants, result
  types and Close capability. Service interfaces, transport adapters and client
  interceptor wrappers consume those facts. Resolve server-only JSON-RPC methods
  at the role boundary; do not emit them on client streams. Effective SSE is
  retained in `MethodTransportData.IsSSE`. SSE adapters capture the endpoint
  context for Recv and accept the explicit context for RecvWithContext. Their
  direct HTTP constructor requires that context. Client wrappers preserve Close;
  shared SSE/gRPC interfaces retain gRPC CloseSend semantics. Keep the client
  stream contract model, typed-client fixture tests and ordinary transport
  controls aligned. Do not absorb gRPC cancellation or mixed-result accessor
  validation into method-set repairs.
- `codegen/service.clientInterception` owns client endpoint role and callback
  applicability before package declarations are allocated. Mixed primary and
  secondary bindings retain ordinary and message operations respectively;
  identical opening-only chains share declarations. Constructors, wrapper
  rendering and CLI command data consume its recorded names through
  `MethodData.ClientInterceptorWrapper`. Transport CLI analysis supplies its
  actual endpoint role, never a second applicability rule. Accessor records and
  canonical StreamData remain shared; do not duplicate them or add runtime cast
  fallbacks. Keep the client dispatch model, ordered callback matrix, mounted
  HTTP/RPC and CLI controls aligned. Shared server/client accessor coverage and
  JSON-RPC server wrapper shapes remain separate owners.
- `codegen/service.interceptorDeclarations` owns the shared Info/accessor method
  union and output-file placement. Build it from both side-local interceptor
  records during service analysis, preserving canonical method order and existing
  symbol identities. Rebuild it under file import alias analysis; never merge
  invocation lists or let a renderer discard client coverage by name. Keep the
  [accessor coverage model](../../../codegen/service/tla/interceptor_accessor_coverage/README.md)
  aligned with ordinary/streaming, imported-type and nonapplication controls.
  Server stream operation signatures and endpoint carriers are recorded once by
  `newServerStreamPlan`, after viewed-result analysis. Service interfaces and
  interceptor adapters consume that plan; do not reconstruct generic Send/Recv
  pairs for JSON-RPC streams. Incoming WebSocket messages use endpoint payloads,
  while error, view and close operations delegate without result interception.
  `admitInterceptorContracts` admits logical field signatures across both sides
  before publication. Method-local `interceptorMethodBindings` owns selectors and
  pointer/value conversion through NameScope and ServiceFieldLayout; shared
  AttributeData carries no physical storage. Rebuild both under import alias
  analysis and use existing attributed codegen errors for incompatible signatures.
  JSON-RPC carrier shape remains a separate contract.
- `expr.MethodExpr.EffectiveStreamingResult` owns result-stream attribute
  identity, including ordinary/final-result fallback. Interceptor validation,
  field analysis and service stream analysis use it. Accessor references derive
  from canonical `ClientStream.RecvTypeRef`, including server accessors; do not
  substitute a JSON-RPC event interface or unary ResultRef. Keep the existing
  MethodData.StreamingResultRef mixed-result marker and eligibility rules.
  The streaming-result identity model and mounted HTTP/JSON-RPC clients cover
  this agreement; protocol-specific server wrappers and mixed unary endpoint
  dispatch remain separate owners.
- HTTP and JSON-RPC SSE handlers defer committing the stream until the first
  frame, except for the raw JSON-RPC `events/stream` GET listener, which opens
  eagerly so clients can observe readiness.
- Generated HTTP decoders check key membership for optional string query
  parameters. They use nil for an omitted key. They use a nonnil pointer for
  an empty or nonempty value. Generated clients emit the key for every nonnil
  pointer.
- Raw JSON (`Any`) object properties use nil for absence, including named
  types. Their transforms apply defaults only to absent optional properties
  when the target context uses defaults and is not a pointer context. Explicit
  JSON null and concrete zero values retain their bytes. Custom Go type
  overrides keep their own representation rules.
- An optional payload attribute selected with `Body`
  (`RequestData.OptionalBodyAttribute`) whose service field can be nil or
  absent, which is any attribute but a primitive with a default value, is
  sent only when it is not nil or absent: HTTP clients send no body and JSON-RPC clients omit
  params. Servers decode an empty body, empty form, or absent JSON-RPC params
  to a nil or absent attribute. A union gets this from its empty
  discriminator. A nullable attribute (`OptionalBodyNullable`) is checked with
  `Present()` and an `Any` attribute against nil. Explicit presence bodies are
  declared with the type that the payload constructor takes, including the
  `loom.Nullable` collection elements of JSON decoding, and are passed to it
  by value; the payload field holds the value without a pointer. Their
  validation requires presence only when the body is required
  (`requestBodyRequired`). JSON-RPC servers decode absent params as `{}`
  only when the body is neither optional nor explicit presence
  (`RequestData.ExplicitPresenceBody`), so absent params of a required
  explicit presence body, or of a nullable or `Any` payload, fail with
  `missing_payload`. A nullable object body gets its own transport
  struct; its `Validate` function takes the `loom.Nullable` of that struct,
  and `TypeData.ValueRef` declares the decoded variable. HTTP, WebSocket and
  JSON-RPC response decoders consume this same value reference; `VarName` is
  the declaration name and cannot substitute for a nullable body value. The
  shared JSON-RPC response writer applies this to success and error bodies.
  An optional non-nullable native object body (`OptionalObjectBody`), whether
  whole or selected, uses a pointer carrier that stays nil for an absent body
  and is validated only when supplied. The server payload constructor keeps
  a selected body attribute nil, or returns a nil whole payload when no other
  bound inputs or credentials need an envelope. Envelope allocation is a
  separate constructor decision; bound inputs and credentials are still
  decoded, validated and assigned when the body is absent. A primitive
  pointer (`OptionalPrimitiveBody`) is decoded the same way into `new(T)`,
  and the constructors read it through `*body`. An array, map, or bytes body
  stays nil for an empty body and is validated only when it is not nil
  (`payloadBuilder.optionalBodyValidateRef`); the constructor of every such
  nil-able body (`InitData.ReturnIsOptionalBody`) leaves the attribute nil
  for a nil body. The client CLI body flag of such an attribute is optional;
  for these nil-able bodies,
  `cli.PayloadInitData.ReturnTypeAttributeFlag` sets the attribute only when
  the flag is not empty, and the CLI declares a primitive body as a pointer
  unless it decodes a user type, such as an alias, as JSON
  (`isCLIBodyPointer`). The client body builder of an optional alias of a
  primitive dereferences the field, which the encoder checks for nil. The
  server validates a request body that is an alias of a primitive, an array
  or a map by value: its `Validate` function reads the value without a nil
  check (`buildUserRequestBodyTypeDetails`), and the decoder passes it the
  body, not its address (`requestBodyValidateRef`). Flags actually decoded as
  JSON consume the retained `Source.Example` through the client body
  `TypeData.Value` runtime plan. Preserve the projected JSON bytes through
  formatting, including explicit null and numeric precision. Do not reselect or
  synthesize examples at the CLI boundary. Plain byte/text flags keep their
  location codec even when the eventual HTTP body uses JSON.
- An empty serialized CLI example means no hint; JSON `null` remains a value.
  Omit unavailable hints from both JSON error constructors and help. Leave an
  optional flag out of a sample invocation when its example is unavailable;
  omit the invocation when a required flag lacks a usable example. Individual,
  aggregate and top-level help must not print empty Example sections. Keep the
  command and parser available. Missing/mismatched retained plans are generation
  errors, not an example-omission policy.
- The HTTP and JSON-RPC client CLI command parsers never name a service type,
  because their package does not import the service packages. An object
  payload without flags, such as an object type without attributes, gets a
  payload builder without parameters in the client package (`buildFlags` in
  `http/codegen/client_cli.go`).
- JSON CLI flags serialize defaults deterministically, including nested
  collections. Optional collection attributes selected with `Body` propagate
  their defaults to the CLI flag metadata. Boolean map keys use the shared
  `internal/jsonkey` JSON options; generated HTTP and JSON-RPC CLI builders
  select `http/cli.UnmarshalJSON` when their types contain boolean map keys.
  Custom JSON/text codecs retain precedence, and the runtime import receives
  a collision-free alias in each payload-builder file.
- `loom.JSONOptions()` exposes the shared boolean map-key options to generated
  code. Apply them at typed branch decoding and value encoding in both service
  and HTTP union codecs and at HTTP body codec boundaries. `Optional` and
  `Nullable` decode through `UnmarshalJSONFrom` and the shared private
  `unmarshalPresenceJSON` owner: retain the enclosing decoder and compose caller
  unmarshaling functions ahead of the boolean-key fallback. Do not restart a
  byte-based decode or replace caller codecs with framework defaults. Outer JSON
  options do not propagate through legacy custom
  `MarshalJSON`/`UnmarshalJSON` methods that start new JSON operations. Preserve
  explicit `json.Deterministic(true)` in custom marshalers. The model under
  `pkg/tla/json_options` reproduces the outer-only failure and the incomplete
  union-only repair, then checks nested option handling at all three layers.
  Its presence-decoding model separately checks caller-option inheritance and
  fallback availability; generated union byte-based codecs remain outside that
  caller-option guarantee.
- Ordinary unary HTTP handlers delegate request context, observation, decode,
  invocation, response encode, and failure routing to the typed runtime helper.
  A response encoder failure that occurs before commit is encoded through the
  generated error contract; a post-commit failure goes only to the application
  failure handler.
  Other generated HTTP handlers use `HandlerLifecycle` for context,
  observation, and commit-aware failure routing. File and raw-body branches
  also delegate writes and cleanup. Generated code retains typed result and
  stream adapters.
- `expr.HTTPServiceExpr.MountPlan` owns physical HTTP, static-file and JSON-RPC
  registrations, including synthetic GET and CORS OPTIONS. Root admission and
  both generators consume the same resolved records; do not re-infer mounts in
  validators, CORS enumeration or file-prefix loops. Service defaults and Files
  paths are prepared before admission. Early parameter inheritance uses the
  guarded service/route path resolver so invalid Parent graphs cannot recurse.
  Preserve Server/Services cohosting, same-service ownership even if unselected,
  and OpenAPI's separate, stricter document identity predicate.
- `expr.validateHTTPPathWildcards` validates the complete inherited route for
  endpoints and Files before generation. Parameters must start a segment;
  static suffixes are allowed, composite or embedded parameters are rejected,
  and catch-alls must terminate the path. Keep this grammar aligned with
  `ExtractHTTPWildcards`, path construction, and mux matching.
- Generated HTTP path builders return escaped paths (`renderPathInitCode` in
  `http/codegen/paths.go`). They escape route literals at generation time and
  string-like values at run time with `http.EscapePathSegment`, or
  `http.EscapePathRemainder` for a catch-all value. Each value is formatted by
  the type of its own param. Clients build the request URL with
  `http.RequestURL`, which keeps the escaping in `URL.RawPath`; a route whose
  builder returns an unescaped literal keeps `url.URL.Path`. The muxer matches
  escaped route literals against the escaped request path and preserves the
  authored pattern in request metadata. Honor a parent router's remaining path
  without modifying the request URL or escaping that remainder twice.
- `Muxer.RawVars` is a required raw-capture contract; `Vars` retains decoded
  values. Generated array path decoders read raw captures and delegate to
  `http.DecodePathArray`, which splits literal commas before unescaping each
  element once. Normal and multipart decoders share this runtime operation.
  Never reconstruct raw captures from decoded values or silently fall back to
  decoded splitting for custom muxes. See the
  [path decoding model](../../../http/tla/path_decoding/README.md).
- All generated static-file routes delegate target resolution and nil filesystem
  defaults to
  `http.NewStaticFileServer`. Directory targets map the captured request suffix
  below the target, while file targets serve the same file for every matching
  route, including exact `/index.html` and renamed aliases. Do not emit a second
  prefix filesystem or shared basename remapping table. Generators must not infer
  target kind from a path extension.
- HTTP SSE `id`, `event`, and `retry` mappings follow the service type pointer
  semantics recorded in `SSEData` (`IDPointer`, `EventPointer`,
  `RetryPointer`, `IDDefault`, `EventDefault`). Servers nil-check and
  dereference optional fields; clients leave them nil when the frame omits the
  field and assign defaults to defaulted ones. JSON-RPC SSE does not map these
  fields onto SSE frames.
- An HTTP SSE data mapping of an optional primitive without a default
  (`SSEData.DataPointer`) follows the same pointer semantics. A String field
  is raw text: servers write the dereferenced value, or no data for nil
  (`writeSSEDataFieldPayload`), and clients leave the field nil for empty
  data. Other optional primitives stay JSON literals, `null` for nil, and
  clients decode them with the decoder (`renderSSEParseAssignment`).
- Protocol errors must use event types compatible with the relevant client
  contract.
- Generated HTTP variables named after path params, query params, headers,
  and cookies come from one variable scope per request, path builder, and
  response or error response (`http/codegen/transport_var_scope.go`). Each
  scope reserves the identifiers that its generated functions declare or
  import. It also allocates the locals derived from each variable, such as
  the raw string form of a header, into `AttributeData.Locals`. Templates use
  those fields and never append a suffix to `VarName`. When a template gains
  a local in one of those functions, add it to the matching list.
- Every per-service HTTP, gRPC, and JSON-RPC file that can reference service
  types imports the `struct:pkg:path` packages itself, as do the service,
  endpoint, client, views, interceptor, and authorization files. Transport
  files append `Service.UserTypeImports`, which `service.SetUserTypeImports`
  sets before any transport data is built. `codegen.File` prunes the unused
  imports. The generators add only `struct:field:type` imports afterward. Do
  not reintroduce a blanket pass that hides a missing import in a direct file
  builder.
- `ServicesData` owns generated relocated type families by physical destination
  path. It allocates reachable nominal declarations and nested bare unions once,
  independently of service analysis order and import aliases. Native union
  declaration collection and visited state use the same physical-path/type-hash
  identity; equal allocated names sort by path then hash. `NameScope` type
  references consume that read-only owner; `NewNameScopeLike` and
  `WithoutPackageNames` retain it. Definition traversal and union builders pass
  their physical location, including inherited generated wrappers. Local type
  families retain their own lazy allocation. Opaque authored Go type spellings
  remain outside this owner. Keep the destination-family model under
  `codegen/service/tla/destination_families` and the shared custom-package
  HTTP/gRPC/JSON-RPC fixture aligned. The earlier external-type models record
  historical fixes and their limited assumptions; canonical spelling alone does
  not prevent complete union-family collisions.
  Generation-wide section emission uses the existing `Files` ledger, keyed by
  physical package and allocated declaration role for service and custom files.
  Keep section paths relative to gen until output File.Path construction; authored
  gen/foo remains a real subpackage. Semantic ServicesData does not own mutable
  emission state. First encountered existing file placement is deterministic for
  fixed evaluated service order; fresh ledgers allow repeated generation.
  Every section producer supplies its allocated Go identity: error type and
  method roles use VarName, not authored Name; wire error names remain under
  the error renderer.
  `AttributeContext.ForAttribute` carries physical destination through conversion
  and default rendering; an import alias alone cannot identify a bare nested
  declaration. Derive source and target contexts before helper identity and
  seen keys. `Attributor.WithScope` preserves each concrete representation
  strategy; clone embedded contexts before rebinding. The recursive default
  renderer derives location at its own entry, including child-object defaults
  passed from an enclosing context. This does not change value admission.
  `Attributor.Name` receives the complete `AttributeContext`; implementations must
  use the owning physical layout when naming inline object definitions. Migrate
  custom Attributor implementations to this signature and regenerate. JSON field
  presence and collection-element presence are independent layout facts.
  Response constructor arguments, validation and conversion consume the prepared
  body TypeData attribute/context used by the decoder, including named-type layout.
  Prepare error bodies before their result constructors; do not reconstruct a
  partial response context or repair it only inside conversion. Bodyless results
  consume the decoded header/cookie binding context independently of body layout.
- `DefaultApplication` owns absent-field action selection. Incoming native HTTP
  Body conversion opts into selected-source defaults after admission; JSON-RPC,
  response, CLI and protobuf conversion remain target-owned. Materialize selected
  nested defaults through the shared renderer, then convert using the same helper
  graph that owns fallibility. Preserve whole-body absence and raw requiredness.
  Unaffected helpers keep their names; changed closures use caller occurrence
  identity and NameScope after discovery. Read original mapped children without
  mutating them; nullable concrete pairs belong to their canonical graph node.
  See the [Body admission models](../../../codegen/tla/default_application/body_admission/README.md)
  and their explicit phase, layout and copy-identity limits.
- A file imports a `struct:pkg:path` package under an alias, such as
  `security2`, only when its name clashes with another import that the same
  file lists (`codegen.AliasClashingImports`). A file builder lists its imports
  first, then renders its sections with the data that `FileData` returns for
  them (`service.Data.FileImports` and `ServicesData.WithPackageNames`). The
  name scopes of that data qualify the renamed packages with their aliases
  (`codegen.NameScope.PackageName`). Resolve every relocated type qualifier
  through the scope of the data, never with `Location.PackageName`, which
  only names import specs and the packages themselves. Derive identifiers that
  other files use, such as transform helper, constructor, and method type
  names, from the package names (`NameScope.WithoutPackageNames`,
  `AttributeContext.NamePkg`). Code that
  adds imports to a header after the builder, such as the JSON-RPC encoders,
  passes them to the builder instead. Import pruning keeps or removes imports
  of one name together, so a file that lists two imports of one name compiles
  only when it uses neither, and the aliases change only code that did not
  compile. Do not replace this with a blanket rename or an import fixup after
  rendering. Compiled pattern validations import `regexp` under an
  alias when the file already has another import named `regexp`.
- `service.PackageBaseName` owns legal Go package bases for both service and API
  example packages: `init` becomes `init_` before existing NameScope allocation.
  Keep authored identities and directory names independent; do not repair illegal
  bases with per-transport reservations or change generic Goify for this purpose.
- `service.PackageName` names a service package and seeds the HTTP service
  import aliases. It adds the `svc` suffix when the service has a transport and a
  `struct:pkg:path` package of its types has the same name, because the
  transport files import both. A transport-less service keeps its name. `SetUserTypeImports` rejects a type placed in the package of the
  service that uses it. Streaming payload and result types keep their own
  locations (`StreamingPayloadLoc`, `StreamingResultLoc`); do not derive them
  from the unary payload or result location. HTTP request, response and
  WebSocket streaming bodies (`httpStreamingBody`) strip `struct:pkg:path`
  from every user type they refer to, including the elements of a collection
  body, so the transport declares its own types and converts them to the
  relocated service types.
- HTTP and JSON-RPC transport and example files import a service package
  under a `svc` alias, such as `ssvc`, when its name equals an import of
  those files (`transportGeneratedImportNames`) or a name that they declare
  where the package would not compile under its own name
  (`transportGeneratedLocalNames`, such as the server receiver `s` or the
  request `r`). `newServiceImportAliases` allocates the aliases.
  `testingx.ServicePackageShadowNames` collects those names from
  generated code by scope, and the HTTP and JSON-RPC local name tests fail
  when the list misses one and compile services named after each. Add a new
  generated name to the list. The example server main allocates its service
  imports in its own scope, which reserves its locals
  (`serverMainLocalNames` in `codegen/example`).
- gRPC analysis copies neutral service data and assigns transport import aliases
  from `newImportAliases`. `newTransportNameScope` reserves the single fixed
  import/local inventories before both protobuf/service import allocation and
  metadata-local allocation. Keep receiver `c`, locals such as `md`/`ctx`, and
  protobuf-shadowing `reqpb` in that shared owner. Generated import coverage and
  `TestGRPCServiceLocalSymbolsScopeInventory` check actual rendered scopes.
  `ServiceData.PkgName` is the protobuf import alias; `ProtoPkg` preserves its
  declaration and wire identity. Neutral service names remain unchanged.
  `metadataVarScope` then reserves actual service/view/protobuf/custom imports;
  request locals and shared response header/trailer locals avoid these bindings,
  including file-specific `struct:pkg:path` aliases from `fileData` reanalysis.
  Do not mutate neutral nominal scopes or add per-renderer escape policies.
  gRPC example files retain service/server/protobuf bindings in private
  `exampleServerServiceData`. Header allocation and every parameter, constructor
  and registration reference consume those exact bindings, without modifying
  cached transport data. Preserve allocation order, service subsets and ordinary
  output. The model under `grpc/codegen/tla/import_aliases` covers reciprocal
  reservation, suffix ordering and retained example bindings; generated compile,
  metadata round-trip, custom import and host-isolation tests cover the seams.
- `conversionCanFail` in `grpc/codegen` owns each source/target conversion's
  transitive error capability. Root constructors, shared helper declarations and
  helper calls query their own conversion pair and physical source context.
  `elementNeedsAdmission` owns nil-message collection admission before wrapper
  normalization; `transformElement` emits it before inline/helper conversion.
  Target wrappers alone do not make outgoing native collections fallible. Keep
  nil optional fields separate, and retain source variables for empty objects.
  Type files and CLI builders must import the error constructor they emit.
  `objectHelperTransformAttrs`
  detaches the body context before selecting helper-local fallibility; never
  inherit an unrelated root's error flag or encode that flag in helper names.
  The model under `grpc/codegen/tla/helper_fallibility` and the mixed-order
  helper regressions cover recursive calls, pure children and propagated Any
  errors. Keep collection-occurrence admission separate from optional fields.
- `makeProtoBufMessageR` lowers scalar aliases to their native protobuf types
  while retaining effective constraints and defaults. Root scalar wrappers must
  traverse this same lowering before validation or conversion. The protobuf scope,
  renderer and `protoBufTypeContext` own physical presence: all scalar message
  fields use explicit presence independent of requiredness or defaults.
  Validation must see that layout before conversion. Scalar wrappers convert
  pointer fields to/from service values; collection elements and scalar oneof
  branches remain values. Defaults apply only to absent optional fields.
  Required fields with defaults still require presence, and service encoding
  must preserve explicit zero values. See `grpc/codegen/tla/scalar_presence`.
- gRPC streaming request finalization must merge the validation of the
  unwrapped payload attribute into the prepared message validation. The
  prepared validation is already non-nil, so `initAttrFromDesign` alone drops
  root array, map and scalar constraints. Preserve element constraints and
  object requiredness, and test both ordinary streams and stream envelopes.
- The fields, oneofs and oneof fields of a gRPC message share one namespace.
  `newProtoMessageNames` (`grpc/codegen/protobuf_message_names.go`) allocates
  their names per message, and the proto renderer, `checkMessageFields`, the
  Go transforms and the validation code (through the `messageFieldScope`
  interface in `codegen`) all use it. Pass the containing attribute: all scalar fields add synthetic oneofs
  to protoc's Go-name reservations. `FieldNames` supplies field selectors, branch selectors, and
  separate wrapper type suffixes. `protoGoName` is only the unallocated base;
  never derive a message selector from it or from `Scope.Field` alone.
  Go allocation follows descriptor order and reserves generated methods and
  getters. Map-entry types can rename a branch wrapper without renaming its
  field. If protoc itself would emit conflicting selectors, oneofs take extra
  `_oneof` suffixes and a `ProtoReflect` field takes `_field` suffixes. Preserve
  existing wire names when protoc's Go selectors are valid. The bounded model
  in `grpc/codegen/tla/field_names` checks allocation order and repair; direct
  tests compare against protoc descriptors and the pinned Go plugin.
- `protoBufScope.Field` ignores service `struct:field:name` metadata without
  mutating it. Protobuf validation must use protoc field names even before
  transport normalization removes service metadata; service structs keep their
  authored field overrides.
- The gRPC client CLI decodes the request message flag with `protojson`
  (`InitArgData.ProtoMessage` sets `cli.FlagData.Unmarshal`), because
  `encoding/json/v2` leaves oneof fields nil. `protoJSONExample`
  (`grpc/codegen/client_cli_example.go`) builds the flag example in the same
  protocol buffer JSON mapping from the proto message attribute and
  `newProtoMessageNames`. A message without a union keeps the example that the
  attribute generates, with keys renamed to the protocol buffer names, so its
  example and the examples generated after it do not change.
- The part of an object key before a colon is the attribute name, and the
  part after it, as in `"n:m"`, is the name of the transport element
  (`expr.AttributeName`, `MappedAttributeExpr.ElemName`). A mapped attribute
  names its attributes and its required attributes without the suffix, and
  `MappedAttributeExpr.Attribute` restores the suffix on both. Go fields are
  named after the attribute, so the shared and gRPC transforms walk objects
  through the mapped attribute and never call `ElemName`, and validation
  looks attributes up in the mapped attribute by attribute name. Service
  JSON tags, union branch kinds (`expr.UnionVariantTag`), the names of
  `OneOf` block unions and of their promoted branch types, view attribute
  lists and validation error names use the attribute name. HTTP and
  JSON-RPC bodies use the suffix as the JSON, form and XML name of the
  field, and so do the OpenAPI schemas and examples, shared runtime projection
  of JSON CLI body examples, and the JSON fields of the HTTP untagged union
  branches: they name the field with `expr.JSONFieldName(expr.ElementName(key),
  att)`. gRPC ignores it: the protocol buffer field and the Go fields of the
  service and pb types use the attribute name. The object validation checks
  the JSON names of the service fields, named after the attribute, and
  `HTTPEndpointExpr.validateBodyElementNames` checks the element names in the
  objects of the HTTP and JSON-RPC bodies of each endpoint, without the
  attributes mapped to params, headers and cookies, so that a suffix that
  collides only in a gRPC type or outside a body is accepted. An attribute
  of an explicit `Body` function or of a type with a reference inherits the
  referenced attribute with the same attribute name
  (`AttributeExpr.FindAttribute`, `objectAttribute` in `Inherit`), and the
  inherited required names use the body keys, so `Attribute("name:n")`
  behaves as `Attribute("name")` except for the element name;
  `validateBodyRequiredPayloadAttributes` and the response body checks
  compare attribute names, and `validateBodyRequiredKeys` rejects a body
  `Required` name that omits the suffix of its key. Header, Param, Cookie,
  MapParams, Body and route wildcard names select payload, result and error
  attributes by attribute name the same way: the expr validations and
  `initAttr`, `initResponseCookies` and the response body finalization, the
  HTTP transport IR and the payload, response and error builders look the
  attribute up with `FindAttribute` or `objectAttribute` and test
  requiredness, defaults and pointers with the key it returns
  (`transportir.Request.BodyOriginKey` for an attribute selected with
  `Body(name)`, `originKey` in the HTTP code generator). The element name of the
  mapping, not the payload suffix, names the header, parameter or cookie. A route wildcard names the
  element of a param, so `Param("key:k")` is the path parameter of `{k}`
  (`HTTPEndpointExpr.PathParams`, `QueryParams`, `ensureRouteParams` and
  `RouteExpr.Validate` match wildcards by element name, and the path builders
  look path parameters up by `HTTPName`); a wildcard that names the attribute
  of a mapped param is rejected.
- Protocol buffer messages always live in the pb package of the service.
  `makeProtoBufMessage` strips `struct:pkg:path` from the message attribute as
  well as from its user types. `makeProtoBufMessageR` resolves explicit message
  names onto normalized occurrences, including nested references; wrapper
  construction retains the name across physical lowering. Declarations,
  references, converters and response contracts consume that normalized name.
  `expr.validateStructMeta` rejects missing or multiple names before lowering;
  no consumer may choose first or last among competing names. Go references
  apply `protoGoName` to the single name. Never add renderer-specific name
  recovery or a fallback for conflicting explicit names.
- The messages that wrap a named primitive, union, array or map (`wrapAttr`,
  `wrapUnionBranch`, `wrapCollectionUserType`) are new user types with their
  own identifiers. Copies and examples share user types by identifier, so a
  wrapper that kept the identifier of the type would replace the type
  wherever else it appears, such as a recursive branch of a union or a field
  of the same named primitive.
- Protobuf conversion helper discovery and representation fallibility consume
  `normalizedTransformAttrs`, which uses the emitter's `protoMessageCompatible`
  rule to unwrap message/union pairs. Generic object/union compatibility does
  not establish matching protobuf shapes. Keep normalization nonmutating and
  retain canonical child identities so recursive analysis terminates. Key the
  query by those occurrences, not allocating type-name lookups; mapped
  field selection still resolves through `FindAttribute` on those originals.
- The message that wraps a named array or map, and the message that wraps an
  array or map nested in an array or map, such as `ArrayOfHolder`, are
  collection messages (`isCollectionMessage`) that the gRPC transforms convert
  inline. Recursion detection (`isInlineRecursive`) skips them and finds the
  object type that reaches itself through them, which converts through a
  helper. The loop variable of a map transform (`transformMapElemVar`) never
  shadows the variable of the target map, because the map depth that names
  it does not tell nested maps apart when a message is recursive.
- `wrapperAttribute` derives contents requiredness from the wrapped type.
  Repeated/map contents may decode to nil inside a present message and still
  represent an empty collection; scalar/union contents retain presence checks.
  Preserve authored length predicates and required containing-message presence.
  Root, named, nested and endpoint-shape paths consume the same constructor,
  including anonymous contract allocation. Do not restore caller-selected
  requiredness or add transport validation exceptions. See the
  [collection contents model](../../../grpc/codegen/tla/collection_contents/README.md).
- Named map and array union branches use their collection message wrappers.
  `unionBranchMessageHelper` must collect conversion helpers for both kinds,
  as well as nested unions. Keep a wrapper for every selected branch, including
  nil and empty maps. `grpc/codegen/tla/map_union_branches` checks this presence
  rule; the map-alias fixture tests it through protobuf serialization.
- Protocol buffer messages are identified by name, and the name scope hashes a
  user type by its name, so a generated message and a design type with the
  same name become one message. The top-level messages generated for a
  method (`<Method>Request`, `<Method>Response`, the streaming request, stream
  item and envelope, and `<Method><Error>Error`) take their names from
  `endpointMessageName` (`grpc/codegen/protobuf_endpoint_names.go`), which
  numbers the name when a design type that a message of the service declares
  has it and a different message (`designMessageShapes`). A design type with
  the same message still shares it, so designs without a conflict keep their
  output.
- Nested collection wrappers reserve names in the same registry as endpoint
  and anonymous messages. `collectionMessageName` shares a declaration only when
  its wire shape and detached complete effective contents contract match.
  Preserve ordered predicates, defaults, nullability and storage facts; named
  edges retain their declaration ID and occurrence facts without traversing their
  mutable children. Never merge predicates from distinct collection occurrences.
  The [wrapper contract model](../../../grpc/codegen/tla/wrapper_contracts/README.md)
  checks faithful predicates, helper closure and equal-contract sharing.
  `collectMessages` keys emitted declarations by generated Go name and checks
  the protobuf name and field shape before reuse. Shape comparison retains each referenced
  message name, even on repeated or recursive edges. This catches explicit-name conflicts at
  every depth and rejects distinct protobuf names that map to one Go type.
  Recursive normalization rebinds repeated canonical type IDs to the first
  message, so copied inline-object graphs cannot retain unnormalized aliases.
- `expr.validateRPCObjectTags` owns parsed numeric domain and per-message identity
  after selected-message traversal. `UnionFieldTags` preserves explicit branch
  precedence and exact derived sums without integer wrap. Keep protobuf renderers,
  checks and `writeProtoFieldShapes` aligned with emitted numbers: a oneof
  container has no field number of its own. Never parse or hash an unused seed,
  rewrite authored tags or repair invalid numbers downstream. Preserve metadata,
  opaque mapping and HTTP-only exclusions. Keep the
  [field number model](../../../expr/tla/field_number_admission/README.md),
  evaluation/CLI rejection, shape equivalence and generated controls aligned.
- A `struct:name:proto` name can give one message to several service types,
  such as customized copies of a type. `registerProtoMessage` keys messages by
  that name and rejects two uses with different fields. `nameProtoConverter`
  gives each service type its own converter to the message in each of the
  server and client packages. The first converter keeps the message name, so
  designs without shared messages keep their output.
- The gRPC client tells the errors of a method apart only by the type of the
  status detail message, so its type switches have one case per message
  (`clientErrorCases`). Errors of one type that share a `struct:name:proto`
  message share the first converter; errors of different types that map to
  one message fail generation.
- protoc resolves the messages of an rpc in the scope of the service first,
  where the rpcs are defined. The service definition qualifies a message that
  has the name of an rpc with the package (`rpcMessageRef`), such as the
  named array `Tags` of the method `tags`.
- An empty object payload or result is an object, not `Empty`: the gRPC code
  generator tests the payload and result against `expr.Empty` and uses
  `isEmpty` only for messages without fields. The converter of such a message
  takes no argument, so the codecs discard the value that they assert
  (`valueVar`), while the stream converters always take the stream item.
- `http.WebSocketStream` owns attachment, one physical reader, bounded inbound
  admission and terminal publication. Generated endpoints supply typed adapters,
  not independent watcher/done/closeOnce state. `WebSocketConfig` owns byte/count
  limits and the hook; `SetConn(ctx, conn, cancel)` configures before adoption and
  binds physical lifetime there. Hook replacements own retiring their inputs;
  nil results retain terminal attachment state after an HTTP upgrade.
  Queue and current-decode reservations share the byte/count budgets; reserve
  space for one in-flight maximum message and count empty messages. Release a
  decode reservation only after its callback returns. JSON-RPC uses that seam
  for envelope parsing and retains its own logical dispatch/demultiplexing.
  The first terminal transition publishes cause and cancellation and releases
  the socket. Natural read failure retains admitted FIFO work for live-context
  readers; overload and explicit close discard it. Preserve raw Close's
  immediate-release contract. Shared handler cleanup, status close and final
  JSON close bound terminal writes independently of application writes, always
  release the socket, and preserve the original handler error/panic. Final JSON
  close shares one second across writer acquisition, final write and best-effort
  peer termination. Its sole pump discards bounded late frames while cleanup waits;
  local closed state must not masquerade as peer termination. Deadline expiration
  after a successful write adds no cleanup error or delivery guarantee. Keep
  terminal framing classification in `releaseConnection`: a raw native
  `ErrCloseSent` means close framing already completed and skips peer waiting.
  Preserve wrapped application encoding errors and independent physical-close
  failures; ordinary data writes must still fail after close framing. Keep
  CloseAndRecv's null half-close nonterminal. Align both message-admission and
  lifecycle models with real-socket and generated transport regressions.
- Keep JSON-RPC envelope validation, batch framing, notification suppression,
  HTTP/SSE negotiation, WebSocket setup, and final stream-response decisions
  in `jsonrpc`. Generated JSON-RPC code supplies typed dispatch, error, and
  stream adapters only.
  `jsonrpc.ReportFailure` owns optional diagnostic callback invocation for
  runtime and generated adapters. Preserve the original context, writer and
  wrapped error, and invoke provided callbacks synchronously once. Never call
  optional errhandler directly or normalize it only in server.New: exported
  per-method handler constructors must share the same policy. Keep protocol
  suppression and failure observations at their existing call sites; this owner
  neither writes responses nor recovers application callback panics.
  WebSocket typed dispatch uses one `writeWebSocketRequestFailure` renderer
  for decode and endpoint failures: original HasID selects suppression or the
  typed error sender, and only sender failure escapes to the receive loop.
  Preserve originating invalid-params observation; request rejection is not a
  service-stream close event. Never suppress all notification dispatch errors in
  ReceiveWebSocketRequest, where they can represent native I/O failures.
- `jsonrpc.Response` owns the wire form of every JSON-RPC response
  (`Response.MarshalJSONTo`): a success response always has a `result`
  member, null for a method without a result, and an error response has none.
  Build responses with `MakeSuccessResponse` and `MakeErrorResponse`; do not
  add an envelope type with an `omitempty` result, because JSON v2 omits
  `""`, `[]` and `{}` as well as null. `Request.Params` is likewise
  `omitzero`: a request omits `params` only when `Params` is nil, so HTTP and
  WebSocket clients and notifications send empty strings, arrays, objects
  and null alike. Generated HTTP clients leave `Params` nil only for a method
  without payload and for an absent `OptionalBodyAttribute`, so a typed nil
  never reaches the envelope as null.
- The unary endpoint of a generated JSON-RPC HTTP client whose payload has an
  ID attribute checks the response to a notification, which the encoder sends
  for an empty ID, with `jsonrpc.DecodeNotificationResponse` and returns the
  zero result instead of decoding a response
  (`writeJSONRPCNotificationResponse` in `jsonrpc/codegen/client_sections.go`).
  Its locals are names that service imports already avoid
  (`transportGeneratedLocalNames`).
- Generated JSON-RPC WebSocket clients share one `jsonrpc.WebSocketClientConn`
  per connection. It is the only reader: it assigns connection-wide request
  ids, routes each response by id, and fails every waiter when the read fails.
  Registration checks, under the same lock, that the connection is still
  usable, so no request registers after that fan-out. Streams hold a
  reference; the last release or the client closes the connection. The last
  release marks the connection closed in the same critical section that
  drops the reference, so a concurrent `Acquire` cannot take a connection
  that is being closed. Generated
  streams wrap `jsonrpc.WebSocketClientStream` and only decode results. Check
  changes against `jsonrpc/tla/WebSocketClientDemux.tla`.
  `WebSocketClientConn.completeLocked` owns call removal, timer release and
  buffered terminal publication in one connection-lock transition. Initialize
  each timer before publishing registration. Response, connection failure,
  timeout, Call cancellation and stream end use this owner; canceled Recv only
  requeues its call while the stream remains active. Expiry is observed by the
  waiter using the registration clock; never replace held results with a later
  timeout or silently unregister a call needed by a losing terminal proposer.
  Keep user callbacks outside locks and stream-before-connection lock order.
  Explicit closure errors share `jsonrpc.ErrStreamClosed`; retain the more
  specific stream and connection sentinels. Empty-queue receives still check
  the connection error. In-flight socket-closed writes retain both their
  semantic cause and socket error, while cancellation and unrelated failures
  remain distinct. Keep `jsonrpc/tla/CloseErrors.tla` paired with direct socket
  races and compiled client tests, including server-streaming receives.
- JSON-RPC reuses HTTP file builders for its encoders, decoders, types and
  paths. `updateHeader` (`jsonrpc/codegen/header.go`) moves only the imports
  below `genpkg/http/` to `genpkg/jsonrpc/`, matching whole path segments;
  service packages such as `genpkg/http_` and module paths that contain
  `gen/http` keep their import paths.
- JSON-RPC mapped error emission shares `mappedErrorBody` across unary, SSE and
  WebSocket renderers. Consume the prepared response EncodePlan, including its
  public ProblemResponse source, and normalize the original error to retain
  outer safe-message/remedy ownership. SSE endpoint-returned service failures
  delegate to the existing terminal SendError mapping; protocol failures keep
  their generic data and request-ID suppression. Do not duplicate that mapping
  in the endpoint handler or change the terminal state algorithm.
- Preserve the generated public `ServeHTTP` middleware and policy chain when
  adding JSON-RPC dispatch branches.
- Generated gRPC clients decode remote errors inside the `RemoteFunc` callback
  passed to `grpc.NewInvoker`. Keep request encoding and response validation
  outside that mapping so their errors retain their identity and fields.
  Decode generic error details with `grpc.NewServiceErrorWithCause` in unary
  and stream clients so the original RPC error remains inspectable. Received
  fields and history stay authoritative; preserve the first-decodable-detail
  rule and existing custom-error mappings.
- The gRPC remote-method builder retains a stream after initial-payload send
  EOF (including wrapped EOF). Final status belongs to `Recv` or `CloseAndRecv`;
  non-EOF send failures still terminate opening. Keep this in the common
  stream-envelope branch, with the `grpc/codegen/tla/initial_send` model and
  compiled client/bidirectional regressions aligned.
- Keep gRPC request context, metadata application, status conversion,
  observation, and clean stream completion in `grpc.ServeUnary`,
  `grpc.ServeStream`, and `grpc.EncodeServerError`. Generated gRPC code supplies
  protocol buffer adapters and typed `grpc.ErrorMapper` callbacks. Do not copy
  the status lifecycle into generated service methods.
- `grpc/stream_context.go` owns per-message cancellation and native I/O lifetime.
  `ServeStream` retains synchronous Decode/Handle and original request cancellation;
  `NewStreamInvoker` owns the client opening context through response decoding.
  Generated adapters retain that context and delegate native I/O to the owner.
  Keep one pending native send and receive; final CloseAndRecv reserves both.
  Context cancellation latches a terminal cause and returns without joining native
  server I/O, which needs handler return to finish. Detach outgoing protobufs,
  keep receive results private, and stop/join completed operation callbacks.
  Admission is explicit: rejected operations cannot finalize a healthy client.
  Every terminal transition detaches parent watches, including registration races.
  CloseSend remains a half-close; final receive and opening/decoding failure release
  the client lifetime. Operation kind is separate from its direction lease:
  terminal half-close admission succeeds without I/O, and terminal release racing
  an unfinished half-close satisfies cleanup without replacing received status.
  Published native results still win; retain occupied slots until late I/O ends.
  Derive this behavior from locked runtime admission, not generated error suppression.
  Conversion, observation and service recovery stay on the
  caller stack. Relay active native-hook panics; contain and diagnose late ones
  without panic contents or late request-state mutation. Keep
  `grpc/tla/message_context` and its mounted cancellation/recovery tests aligned.
- gRPC error status and details share one runtime classification in
  `grpc/error_contract.go`. Follow transparent single-cause wrappers, stop at
  an explicit ServiceError, GRPCStatus or recognized designed contract, and
  classify independent join branches separately. An aggregate keeps only a
  unanimous status; otherwise it uses Unknown. Generic public fault details
  never borrow branch-specific names, history or retry traits. Do not use
  tree-wide `errors.As` or `status.FromError` to select a response owner.
  Keep `grpc/tla/error_contract` paired with direct runtime and compiled
  unary/streaming declared-error tests. Raw context cancellation/deadline
  sentinels are native termination outcomes after explicit owners, producing
  canonical context messages without fabricated fault details. Clients decode recognized details
  and otherwise preserve the received error; never replace it with a synthetic
  fault or the local context's error.
- `pkg.ResolveErrorMessage` owns default public message selection and reports
  whether an explicit safe override selected it. `pkg.ErrorSafeMessage` exposes
  the message alone for transport emitters.
  A direct `SafeMessage` overrides named public error text; transparent
  single-cause wrappers add no message. Independent joins without an explicit
  outer owner use `internal server error`. HTTP detail and gRPC default
  status/detail/history consume this owner; history masking uses the returned
  override flag, never a separate remedy traversal or message-text comparison.
  Nil, empty, or code-only outer remedies do not hide an intermediate safe
  owner. JSON-RPC emitters already
  use the message projection.
  Preserve the original diagnostic error and cause. `grpc.NewStatusError` and
  explicit `GRPCStatus` remain author-owned protocol messages; designed typed
  bodies remain public authored data. Keep `pkg/tla/error_disclosure` aligned
  with runtime and generated wire regressions.
- Generated transport observability must remain dependency-free and must never
  emit bodies, params, tool arguments, credentials, or result payloads.
- `http.DecodeResponse` owns original response-body cleanup, bounded restoration
  and error composition for generated HTTP/JSON-RPC decoders and notification
  responses. Generated callbacks own typed/status decoding only. Raw/file success
  transfers the original body; failed metadata validation closes it. Never add a
  second endpoint close or discard a close/read error. The response-body model
  under `http/tla/response_body` records ownership and joined-error invariants.
- Keep HTTP, gRPC, and JSON-RPC semantics distinct unless a deliberately shared
  transport core owns the behavior.
- `http.DecodeMultipartRequestWithLimit` owns multipart source admission before
  parser creation and completion before success for built-in collection and
  generated custom callbacks. Reuse `requestBodyLimitReadCloser`; retain observed
  source errors without changing raw reader retry behavior. A parser boundary EOF
  is not source EOF. Count read-ahead/epilogue once, normalize size errors, avoid
  extra draining after callback failure, and leave Close with the server. Keep
  the source-budget model and mounted controls aligned; never restore per-part
  value budgets or a reader-taking API that cannot see the request source.
- Keep deployment-owned HTTP policies composable at generated method fields.
  Request body policy must cover built-in JSON, text, form, and multipart
  decoding while exposing the same bounded reader to raw-body services.
  Response-cookie policy may alter only deployment-owned `Domain`, `Secure`,
  and `Expires`; designed cookie attributes remain immutable. Strict response
  negotiation and derived HEAD remain opt-in.
- Canonicalize implicit service collections after validation and before
  generation. Preserve explicit `Server.Services` order; do not let Go package
  initialization order churn aggregate clients, CLIs, or transport contracts.
- A union HTTP or JSON-RPC body gets its own Go transport types. `expr`
  suffixes the branch types of the body, as for object bodies. The HTTP code
  generator renames the union in its private transport IR copy to
  `<Endpoint>RequestBody`, `<Endpoint>StreamingBody` or
  `<Endpoint>[<Status>]ResponseBody` (`nameUnionBodies`). It collects union
  types from that same IR (`collectHTTPUnionTypes`) and visits each body user
  type once by its hash, which names its Go type, not by its identifier: the
  body types of a result type, such as the response body and the element of
  a collection of it, share the identifier and hold different branch types.
  The layouts of the body types (`recordUserTypeLayout` and the
  `JSONPresenceTypes`, `PresencePointerTypes` and `PresenceUseDefaultTypes`
  maps of `codegen.AttributeContext`) are keyed by the same hash, because the
  request and response body types of a result type share its identifier and
  have different layouts. OpenAPI keeps the service union names, so do not
  rename the union in `expr` or in the shared IR.
- `internal/httpencoding.Resolve` owns parameter grammar, defaults and key
  claims. Its recursive `Codec.Branches` retains each alternative's effective
  grammar and source-aware whole-value/item application. Captured union codecs
  drive schema and typed decoding independently; do not reconstruct policy in
  individual transports.
  `expr.HTTPValueShape` and the importer's independent `urlShape` adapter retain
  scalar property and key/value domain facts. `CheckNamespaces` owns literal,
  bracket-prefix and residual claims. Keep exporter/importer/expr decisions here.
  Named query maps and form objects/maps retain JSON defaults; explicit style
  selection enables scalar collections and objects in the supported text grammars.
  Whole-query and root-form layouts remain separate. JSON subtrees retain their
  physical JSON carriers while enclosing forms keep native fields.
  `http/param_*.go` owns raw tokenization, escaping, alphabet admission and wire
  operations; generated native adapters own Go types, defaults and validation.
  Text Bytes preserve raw bytes through location escaping and alphabet checks;
  JSON Bytes retain base64 encoding.
  Response constructors consume decoded response bindings, never request fields.
  Root collections have one payload-owning binding; transport-only session
  cookies do not count. Parameter metadata is rejected on effective JSON bodies.
  Typed `MediaFormCodec` callbacks connect resolved form fields to default media
  factories; keep them scoped to one encoding call and restore request context.
  Required zero-key values fail before publication or response commitment.
  Keep the serialization and parameter-codec models, mounted wire controls,
  namespace/shape agreement and independent regeneration checks aligned.
- Imported structured response content is explicit in the DSL even without
  headers. Use the shared schema Body/OpenAPIBody renderer and object carrier;
  do not infer body presence from direct or inherited field counts. Constructor
  legality and response presence are separate obligations; keep the imported
  headerless, selected and inherited empty-object wire/spec controls aligned.
- `expr.explicitHTTPResponseBody` prepares runtime response shapes.
  Documentation bodies own a copied schema graph and finalize it directly;
  they must not acquire runtime wrappers or forced canonical component names.
  `attributeValidator` separates schema visits from runtime codec admission.
  Schema validation preserves contract constraints while omitting generated
  untagged codec shape restrictions; never share its visited cache with runtime
  validation. Keep the documentation-schema model and raw-body specimen aligned. Preserve authored zero-field objects; only the `Empty` sentinel
  means no explicit body. Field-count inference belongs to the separate inferred
  body projection. Response plans, codecs and OpenAPI consume the prepared shape;
  never compensate for discarded presence in individual generators. Keep the
  response source-binding model and HTTP/JSON-RPC wire controls aligned.
- The HTTP code generator declares the request and response body types, and
  the user types nested in them, from the normalized bodies of its transport
  IR (`transportir.Request.Body`, `Request.StreamingBody`,
  `ResponseStatus.Body`). The union types and the transforms use the same
  bodies. The normalization replaces an alias user type with its underlying
  type and a named union user type with its union, so a type declared from
  the evaluated `HTTPEndpointExpr.Body` or `StreamingBody` refers to types
  that the generated code does not declare. The WebSocket payload constructor
  keeps the name of the evaluated streaming body user type
  (`initWebSocketPayloadConstructor`), and `Stream.RequestMessage` keeps the
  evaluated body for the response contract message names.
- Allocate endpoint body names before the HTTP type and layout registries
  (`nameBodyTypes`). Reserve nested types and every preferred body name before
  assigning collision suffixes; retain one allocation for copies of a body.
  Keep this renaming in the Go transport IR so OpenAPI names stay unchanged.
  Named scalar request wrappers also need an endpoint-owned expression ID,
  and the expression copy key must distinguish transport wrappers from
  authored types structurally: an authored name can equal any wrapper ID
  string. Copies preserve the private wrapper marker, and example memoization
  uses it to keep authored and wrapper values separate. The public example
  cache API retains authored-type IDs. The models in
  `http/codegen/tla/body_type_names` check copy, example and naming boundaries.
- HTTP/JSON-RPC conversion constructors share one package owner:
  `ServiceData.finalizeConstructors` runs after wire and CLI declaration analysis.
  Its server/client registries reserve other package declarations, then intern
  complete `constructorPlan` declarations (parameters, result and emitted body).
  Rendering uses that same plan; matching signatures or target types alone do
  not establish conversion identity. Collect constructors independently of type
  deduplication. Rebuild response encoding plans after allocation because they
  retain complete call expressions. FileData import reanalysis must retain the
  allocation relationships. Keep the constructor-ownership model, package
  inventory, selected-field runtime and client/stream/import controls aligned.
- Declaration and helper identifiers use the allocated concrete name from
  `GoValueTypeName`; nullable `GoTypeName`/`GoTypeRef` expressions remain use-site
  storage references. Projected declaration construction normalizes local inputs
  to the intrinsic named declaration without mutating the occurrence graph.
  Selected-view validator definitions and calls use `NamedValidationFunction`
  for their shared identity. Service, view and HTTP named union collectors retain
  their existing hash/cardinality and client/server membership owners. Keep the
  [projected declaration identity model](../../../codegen/service/tla/projected_declaration_identity/README.md)
  paired with both-order identity tests and generated transport/view controls.
- Shared service view validation retains the occurrence carrier separately from
  the intrinsic named validator parameter. `viewValidationCarrier` owns field
  and element presence, concrete access and call arguments. Occurrence Nullable
  unwraps before an ordinary helper; intrinsic helpers accept their wrapper and
  skip absent/null values. Required root, field and collection-position admission
  belongs at the call boundary. Root nullable bodies unwrap before field access;
  diagnostic paths remain the caller's path. Keep viewed metadata envelopes
  non-null independently of nullable Projected payloads and derive their refs via
  NameScope. Method occurrence nullability also participates in viewed-envelope
  reuse and constructor identity; canonical projected declarations stay shared.
  Preserve the occurrence on Projected and adapt canonical projection calls in
  both directions. Transport validators use the recorded `Validate.Name`.
  Projection entry nil guards apply only to physical pointers; shared
  nullable conversion preserves absence/null. Keep the selected-view carrier model
  and complete ordinary/occurrence/intrinsic/root-occurrence HTTP/JSON-RPC runtime matrix aligned.
- A named union, a user type whose attribute is a union, is declared as the
  union type itself under the name of the user type: in the service package
  (`collectUnionTypes`), as a streaming payload or result
  (`buildStreamAttributeData`), and as a projected type in the views package,
  where it takes the `<Name>View` name (`collectViewUnionTypes`). Never emit a
  type definition for the user type. Key union declarations by the referenced
  type's hash, as `NameScope` does, rather than the underlying union's hash:
  raw constructor unions and promoted block branches may share an underlying
  union while referring to different Go declarations. The model under
  `codegen/service/tla/union_declarations` checks collection order and reuse.
- Create promoted block branches with `RootExpr.NewUnionBranch`. Their
  private definition identities prevent DSL copies from merging definitions that
  have the same preferred name. `RootExpr.Prepare` walks source attributes by
  stable paths, reserves authored names and all branch base names, and assigns
  one final name to every copy of a definition before transport preparation.
  Copy memo keys separate private identities from authored string IDs; do not
  encode temporary identities as reserved-looking names. Walk types by pointer
  when evaluating their DSL. Do not let declaration order enter generated
  identity. The model under `dsl/tla/union_names` checks copy identity,
  reservations and ordering. Extend the source-root collector when adding
  a design position that can contain user-authored types.
- Reserve raw union names in the views scope after projecting their branches
  and before rendering enclosing result conversions. Qualified references
  reuse that allocation; they cannot safely allocate names for another package.
  The model under `codegen/service/tla/view_union_names` checks this ordering.
- Copies of union branch attributes must keep their canonical type references
  without traversing unfinished definitions. Use the private DSL helper
  `copyAttributeKeepingType` for named unions, promoted branches and view
  attributes. It isolates metadata entries, validation records and docs while
  preserving type identity. Union branch cycles, including cycles through
  collections, are rejected during design validation because their transforms expand inline; recursion
  through object fields remains supported. The bounded copy and expansion
  models under `dsl/tla/union_copy` reproduce both failures and check the copy
  ownership and cycle-rejection rules.
- `expr.Project` owns recursive selected-view semantics through ordinary
  wrappers, arrays/maps, collections and union branches. Each nested result
  selects its authored view or its own default independently of its parent.
  `projection_conversion.go` binds detached selected graphs to complete physical
  carriers; never prune shared physical declarations or invent Go type names.
  Lower projected carrier package placement before allocating names or taking
  detached conversion snapshots. Canonical service types retain authored package
  locations. Keep the carrier-location model, recursive reference tests and
  custom-package compilation checks aligned with that preparation order.
  Keep one `GoTransform` renderer. Its helper allocator must retain semantic
  source/target identity through `DupAtt` and use the same name for calls,
  declarations and recursion memoization. Preserve the different physical
  layouts of named pointer carriers and anonymous objects. Keep
  `codegen/service/tla/recursive_projection` aligned with these boundaries.
- Custom String semantics belong to `pkg/string_representation.go` and the
  shared conversion/default plans. `internal/representation` identifies actual
  physical overrides. Validation projects text once; default parsing uses fresh
  targets. Preserve authored method-set precedence and native defined strings;
  never substitute JSON, panic, or discard a failed default. `GoTransform`
  returns code, helpers and fallibility together. Its selected conversion graph
  keys physical references and presence/default contexts, then propagates
  failures to a fixed point. Transport callers consume this owner and check the
  error before publishing results. Keep the custom-representation TLA+ models,
  mixed sibling-order tests and bounded generated consumers aligned.
- The shared service-to-view constructor owns the output contract: reject a nil
  object, select and project the view, then run its generated validator before
  returning a result. Unknown views and violated constraints become Loom faults
  wrapping the validation cause. Keep this in `buildViewedResultInit` and its
  renderer so endpoints, interceptors and stream senders share the boundary.
  Object projection helpers preserve nil so collection validation can reject
  non-nullable nil elements without a panic. Nil and empty result collections
  remain valid empty collections. Do not validate excluded fields or reclassify
  errors returned by services or client-side conversion. See the
  [output contract model](../../../codegen/service/tla/result_output/README.md).
- HTTP SSE and WebSocket senders select the response-body constructor from the
  validated projected result view through `writeServerStreamBodySelection`.
  SSE retains the complete response-body family. Mapped data membership comes
  from that selected body's finalized value plan; an omitted field uses its
  existing codec's empty representation without restoring a required/defaulted
  canonical field. Keep the selected-view body model and generated controls
  aligned; sequential view changes are distinct from concurrent SetView safety.
- The JSON-RPC servers build the response body of a viewed result with the
  constructor of the body of its view (`viewedResultBodyInit` in
  `jsonrpc/codegen/stream_viewed_result.go`), as the HTTP response encoders
  do. The unary HTTP handler renders the view that the endpoint returned and,
  when the design fixes no view, names it in the `loom-view` header that the
  client reads; the streams first project the result with `NewViewed<Type>`.
  Stream envelopes take `loom_view` from that same projection. Both endpoint
  and connection senders carry it on notifications and success responses;
  errors omit it. Dynamic SSE streams sample view selection under their mutex.
  Viewed stream clients reuse the projected response decoder and validate each
  frame independently, reject fixed-view mismatches, and fall back to fixed or
  default selection only when the marker is absent or empty. Preserve ordinary
  non-viewed message bytes. Keep the bounded models in `jsonrpc/codegen/tla`
  paired with generated wire, decoder, and raw GET listener tests.
- The server endpoint of a method whose result is a result type returns the
  viewed result, while the result accessors of interceptors take the result
  type. The server wrapper of an interceptor with result access
  (`renderViewedResultInterception`) converts the endpoint result with
  `New<Type>` for the interceptor and projects the returned result with
  `NewViewed<Type>` and the view of the endpoint result, or the view of the
  design. Other interceptors and the client wrappers pass values through.
- HTTP and gRPC client-streaming endpoints return nil after the service sends
  its final result through `SendAndClose`. Reject unary result access there and
  allow streaming result access for those final responses. JSON-RPC WebSocket
  client-streaming service methods return a canonical result per request; keep
  their ordinary result boundary and reject final-response streaming access. Preserve dynamic `SetView` on generated server interceptor
  wrappers. Intercept canonical values at send/receive operations; do not wrap
  the nil endpoint return as a viewed result or buffer final sends. Check the
  lifecycle model in `codegen/service/tla/FinalResultInterceptor.tla` and pair it
  with compiled server/client tests of normal, blocked and failed operations.
- Untagged branch validation receives the actual physical attribute context and
  view mode from its ordinary or projected builder. `codegen.ValidationCode`
  owns nil guards, dereferences and requiredness; never construct an ordinary
  context inside the shared branch helper or add predicate-specific patches.
  Keep `codegen/service/tla/union_validation_context` aligned with ordinary,
  projected, defaulted and selected-view controls. Optional recursive traversal
  is a separate owner and is not established by this context model.
- Named projected object carriers keep required unions as values and other
  fields as pointers or collections. `projectionCarrierValidation` normalizes
  requiredness in the detached conversion graph to match that physical layout,
  so union access stays direct and other reads stay guarded. Anonymous objects
  retain physical requiredness and tags because those affect Go type identity.
- Shared `GoTransform` conversion into pointer carriers preserves absent object
  fields, named scalar pointers and collections independently of full-type
  requiredness. A selected view may legitimately omit them, and its validator
  runs after transport-to-view conversion. Do not materialize missing required
  collections in that carrier or dereference required named scalar pointers.
  Value-target default application and required-array encoding remain separate.
  Keep this decision in the shared transformer, used by unary and WebSocket
  response constructors, rather than adding transport-local guards. The bounded
  [presence model](../../../codegen/tla/projected_presence/README.md) records the
  panic and collection-presence counterexamples and its assumptions.
- Shared service analysis collects custom error types from evaluated HTTP and
  JSON-RPC endpoint mappings as well as service/method declarations. Inherited
  mappings can retain an API error type even when the local error uses the
  default type. Collect mapped custom types before payloads to avoid duplicate
  declarations when they share a type, and retain default constructor precedence.
  Package-name allocation and self-import validation traverse those same mapped
  types. Error descriptors and HTTP body constructors resolve the evaluated
  mapped type's location, which can differ from the method error of the same
  name. Do not emit unused API errors or errors replaced by local mappings.
- Explicit body DSL functions inherit from the full source attribute, including
  inline payload requiredness. `AttributeExpr.Inherit` copies requirements only
  for selected target fields; request-body validation reads `AllRequired()` so
  named payload requirements are included. Before finalization, `AllRequired`
  resolves Reference and Extend requirements with cycle protection: references
  select only existing fields, while extensions include inherited fields. Do not
  copy transport-only required names into a body schema.
- A method result that customizes the requiredness of a result type, such as
  `Result(RT, func() { Required("x") })`, is a renamed copy that keeps the
  identifier of the result type. The service analysis keys projected and
  viewed result types by identifier and name (`projectionKey`), so the result
  type and each copy get their own projected type, viewed result type and
  `NewViewed<Type>` constructor. `ViewExpr` retains authored required/optional
  overrides separately from effective validation. Recompute view requiredness
  from each customized parent before projection and after finalization. Copies
  own view metadata, validation and override slices; preserve nil views until
  collection DSL evaluation inherits element views. Derived HTTP response views
  must preserve authored overrides too. A projected HTTP client body carries the
  projected validation on both the outer attribute and its result type so field
  declarations and conversions use the same requiredness.
- Method-level `Extend` on a named payload or result, including streaming
  positions, must give the copied type its own name. Store inherited bases on
  the copied user type attribute so emitted fields and requiredness share an
  owner. Plain uses must retain their original shape in either traversal order.
  Compose inheritance before validation; create automatic default result views
  from the effective shape during finalization. Preserve explicit view selection.
- Keep requiredness and nullability orthogonal. `expr` owns semantic
  nullability; shared service models use `loom.Nullable[T]` for null-admitting
  object fields; JSON decoding boundaries alone use `loom.Optional[T]` for
  optional non-null fields. Reject nullable shapes at transports that cannot
  preserve absent, null, and concrete states instead of weakening the service
  contract.
- gRPC nullable admission inspects complete service contracts before transport
  finalization and recursively pairs local message/metadata declarations with
  source-owned types. Preserve authored local descendants and scalar wrapper
  intent without mutating either graph. The shared positional predicate admits
  nullable Any only at message roots/fields; collection/union positions and
  metadata do not inherit that exception. Keep both ordering and local-traversal
  models in `expr/tla/grpc_presence_admission` aligned with complete DSL and
  generated Any roundtrip controls.
- CLI field loading returns the zero value of the declared builder result type
  on conversion or validation failure. Schema kind cannot decide Go nilability:
  nullable and custom carriers can be values even for object-shaped payloads.
- Preserve custom scalar conversion metadata and allocated raw/value locals
  when deriving HTTP payload constructor arguments. CLI custom string fields
  parse raw flags with UnmarshalText, validate the raw text, and retain optional
  pointer semantics. Request encoders format custom values consistently with
  path builders through fmt.Sprint; custom types own their wire representation.
- JSON-RPC `Server.ServeHTTP` is an explicit dispatch method that consults the
  configured handler chain at request time. Mount must bind that server method,
  not a promoted method on the embedded handler. `Use` may run before or after
  mounting, but configuration must finish before serving requests. See the
  [handler dispatch model](../../../jsonrpc/codegen/tla/handler_dispatch/README.md).
- Ordinary and custom multipart request decoders share `requestDecoderPartials`.
  `RequestDecodePlan.ElementsMustValidate` owns bound-field error requirements;
  each enclosing wrapper declares its accumulator and barrier. The outer custom
  path retains its body-error and Basic responsibilities. Section construction
  supplies error-return arity; partials must not assume a payload return or add
  a second mapping/conversion policy. Keep callback-before-elements-before-Basic
  ordering and `http/codegen/tla/multipart_decode` aligned with generated wire
  tests, including optional, collection, credential and custom-scalar bindings.
- `RequestDecodePlan` allocates distinct URL-capture, JSON-RPC params-byte and
  query locals after authored field names. HTTP, multipart and JSON-RPC decoder
  renderers consume those names; never reuse a protocol local for another wire
  representation or bypass typed path bindings to avoid a collision.
- Generated request decoders derive root nullability from the evaluated body
  and pass `http.WithNonNullableBody` to decoder factories for non-nullable
  bodies. The built-in JSON decoder rejects root null before unmarshalling;
  optionality still controls EOF independently. Custom decoder factories own
  their codec contract.
- Generated HTTP client response decoders apply the same policy per body
  occurrence: `TypeData.AllowsNull` comes from the shared `bodyAllowsNull`
  predicate at the emitted (possibly selected) body. Neither a nullable parent
  nor optionality of the selected field licenses null for that body: optionality
  controls absence and Nullable controls present null. Non-nullable ordinary
  bodies pass `http.WithNonNullableResponseBody`, a shallow copy of the response
  and request; media variants keep `DecodeMediaResponse` and their branch policy.
- Projected collection view validation checks nil elements before calling the
  element validator. Reject non-nullable elements with an indexed error and
  skip validation of nullable nil elements.
- JSON decoding types use the existing `loom.Optional[T]` carrier for non-null
  array elements and map values. Its decoder rejects null before conversion can
  erase it, including viewed HTTP/WebSocket responses. Authored nullable elements
  retain `loom.Nullable[T]`. Invalid null elements are decoding errors: HTTP
  clients preserve the JSON semantic cause, HTTP requests use the safe `decode_payload`
  problem contract, and WebSocket receivers preserve the decoder error. Keep
  selected-view requiredness in view validation; do not add parallel per-view
  null scanners. See the [collection decoding model](../../../http/codegen/tla/collection_decode/README.md).

## Dependency Baseline

See the [dependency inventory](references/dependency-baseline.md) for the current
upgrade evidence, removed workarounds and remaining upstream release conditions.

Follow the latest-stable dependency policy in `AGENTS.md`. The root `go.mod`
selects Go and library versions; `Makefile` owns the linter and protobuf-tool
pins; the Node contract job pins Node in `.github/workflows/test.yml`.
Use the stable golangci-lint bundle for Staticcheck in both handwritten and
generated code; `.golangci-generated.yml` enables analysis of generated files.
Do not restore a separate Staticcheck installation or old-Go analyzer workaround.
Keep nested fixture modules and documented external-tool recipes aligned when
updating these owners. Do not reintroduce old-version matrices or compatibility
flags such as `go mod tidy -compat=1.17`.

Use `go.yaml.in/yaml/v3` for Loom-owned YAML serialization. The OpenAPI importer
uses `github.com/pb33f/go-yaml`, the native node API of the current stable
libopenapi release, for both source inspection and parser model nodes. Do not
convert through abandoned YAML modules or retain the YAML v4 release candidate.
The SSE correctness pin and its upstream return condition are documented below.

## Verification Strategy

Follow the validation scope rules in `AGENTS.md`. Ticket acceptance uses direct
regressions, affected packages and a bounded selection of representative
generated-output and transport cases. Keep the full exported-design corpus for
separately chosen audits after major cross-cutting changes; it is not a ticket
review or commit prerequisite. Preserve valid evidence and rerun only checks
invalidated by later changes. Do not multiply every catalog entry across
revisions and isolated runs as a routine ticket gate.

Use the [formal model index](references/formal-models.md) alongside direct tests
for ownership, ordering and semantic projection changes. New weaknesses require
counterexample/model and correspondence-ledger updates, affected claim review,
audited checks and independent re-review before dependent implementation relies
on the result. A passing model does not establish generated-Go correctness.
Keep sources, configurations, theorem manifests, toolchain pins, run instructions
and concise findings; follow the index's cleanup rule for task-owned compiled
and checker output after validation and review, preserving active dependencies.

For framework and codegen bugs, add the failing direct test first. Pair the test
layers that apply:

1. direct seam tests for `expr`, shared IR, generator sections, or runtime logic
2. structural assertions for emitted contract/code shape
3. rendered or golden coverage
4. compile-after-generation coverage
5. relevant integration and adversarial transport cases

OpenAPI changes require:

- direct structural assertions
- meaningful rendered specimens under `http/codegen/testdata`
- exact-byte comparison across process-isolated generations when output
  determinism is part of the contract; same-process or semantic comparisons do
  not exercise independent map seeds
- deterministic nested serialization from every custom marshaler that can
  contribute map-valued schema, example, extension, or reference content
- JSON v2 lint coverage that rejects direct `json.Marshal` calls inside
  `MarshalJSON` methods unless they pass `json.Deterministic(true)`
- `libopenapi` parsing
- Vacuum linting with the pinned contract rules and invalid-spec controls
- downstream consumer smoke generation where applicable

Serialization migrations must preserve error identity as well as successful
decoding. At JSON request boundaries, test empty, JSON-whitespace-only,
malformed, truncated, and valid bodies through both the handwritten runtime and
generated required and optional body handling. At the generated transport seam,
assert HTTP status, problem code and detail, service invocation, and decoded
payload state.

Keep SSE request-ID names in DSL form in the transport IR. Resolve
`SSEData.RequestIDField` with `GoifyAtt` at the Go generator boundary, using the
payload attribute metadata; retain the separately evaluated pointer semantics.

The SSE library owns framing, parsing, event limits and event memory. Shared
`http.SSEStreamReader` adapts its iterator with serialized reads, context-triggered
body closure and serialized iterator release. HTTP and JSON-RPC clients consume
parsed events directly; do not reintroduce framing or reparsing in generators.
EOF discards an incomplete block after delivering preceding complete events.
See the [framing and lifecycle models](../../../http/tla/sse_framing/README.md).

Use the released `github.com/tmaxmax/go-sse v0.12.0` pin. It includes
[upstream PR #61](https://github.com/tmaxmax/go-sse/pull/61), so the temporary
fork is no longer needed. Keep runtime and active fixture/interoperability
modules on the same verified upstream version. Preserve the isolated historical
form-library investigation's original snapshot. Dependency updates must retain
incomplete-tail, underlying reader-error, cancellation and generated transport
checks. Do not add local EOF filters or a parser replacement.

SSE changes require coverage for:

- happy paths
- pre-stream endpoint failures
- protocol-level error event compatibility
- compile-after-generation
- branch-specific connection timing

Node construction uses one `nodeConstruction` release stack. Enroll successful
local acquisitions immediately and private withdrawal before writes; unwind in
reverse without stopping on errors. Transfer before Subscribe/runtime starts.
Never call full-node cleanup for partial construction or delete shared pool keys.
Keep node-only NodeConstruction and worker WorkerPublication models separate;
finite subordinate Close and borrowed command budgets belong to streaming/rmap
and redisop. Report uncertain rollback instead of inventing atomicity.

Worker construction is owned by `Node.AddWorker`: register an in-flight attempt
under the node lifecycle lock, prepare an unsubscribed Reader before publication,
then transfer and start under the same lock. Close joins attempts outside the
lock before releasing borrowed resources. `abortAdmission` withdraws only the
unique attempt's private stream and membership/heartbeat, collects cleanup errors,
and never invokes handlers or renews leases. Reuse WorkerPublication's bounded
NOMKSTREAM/unacknowledged-event recovery model; stale replicas do not require a
new retained-drain runtime. Recovery retains existing event-expiry limits.

Ticker local resources are owned by `pool.Ticker.stopLocalLocked`: constructor
abort, Close and Stop use the same idempotent transition; shared map state is
borrowed and is never constructor rollback. Guard both tick admission and the
shared timer-rearm path so already-selected work cannot revive a closed ticker.
Keep global deletion before local cancellation and keep event-goroutine waiting
outside locked teardown. Reuse `pulse/pool/tla/ticker_lifecycle` and its focused
constructor/close/retry controls across remote observations. Authoritative CAS
absence and every event-loop exit use that same teardown owner. Check
TestAndSetEx existence before interpreting its previous value; absence is not a
serialized timestamp. Complete local teardown before signaling goroutine exit.

Consumer numeric admission runs after option parsing and before native setup:
`validateConsumerBufferSize` owns Reader/Sink nonnegative channel capacity;
`newSink` admits positive acknowledgement grace. Keep zero buffers and documented
zero blocking durations valid. Rotation and stale cleanup derive from
`consumerKeepAliveExpired`; do not multiply an admitted grace by two, which can
overflow a positive duration. Direct command-hook tests prove rejection before
publication, and arithmetic/native-owner controls retain the strict threshold.

Streaming and rmap share `pulse/internal/lifecycle.Lifetime`: Stop seals admission
and cancels before I/O-held locks; Close performs cleanup once and joins every
caller. Internal worker exits signal Stop without joining themselves. Preserve
Reader's unpublished cursor lookup exception and Sink's admitted registration
cleanup. Do not use Sink.Close's context to return before its workers stop.
`pulse/internal/redisop` owns borrowed client facades, preserved hook snapshots,
finite command/socket budgets and whole-operation CAS/setup deadlines. Its Read
plan couples capped native BLOCK with response headroom; never close a facade or
mutate caller Options. Caller deadlines and stricter positive limits still apply;
native driver socket timing means there is no fixed five-second Close SLA.
Keep automatic filter/malformed ACK bounded while external Ack and producers
retain caller ownership. Never-returning caller callbacks are outside the bound.
Keep `pulse/streaming/tla/read_shutdown` and native empty-poll, cancellation,
concurrent-join and registration controls aligned; miniredis cannot prove socket
shutdown. Keep all active Pulse Redis imports on `github.com/redis/go-redis/v9`.
v9.24.0 shipped the hook-copy fix; Loom pins v9.24.1. The model directory's
`dependency_fetchability.md` records the earlier fork and the import migration.

Pulse (`pulse/pool`, `pulse/streaming`, `pulse/rmap`) tests run against
miniredis by default, so `make test` stays hermetic. miniredis does not model
every Redis behavior: it lacks the Lua `struct` library (the test helper
prepends a shim), keeps pending entries of deleted stream ids as Redis 6.2
does, and accepts commands that older servers reject. Changes to pulse Lua
scripts, stream, consumer-group, or expiry commands require the real-Redis
tier:

- Pulse supports only the latest stable Redis release, currently 8.12.2.
  `make test-pulse-redis` starts the image pinned in `scripts/test_pulse_redis.sh`
  with Docker and runs `./pulse/...` with `-race`. GitHub CI uses this same
  runner and pin. Update the pin and public guidance when adopting a newer
  stable release. `LOOM_PULSE_REDIS_ADDR=host:port` selects an existing server.
- The shared helper is `pulse/internal/redistest`. Each package uses its own
  database and flushes it per test, so point the tier at a disposable server
  only. It refuses a non-loopback address unless
  `LOOM_PULSE_REDIS_ALLOW_REMOTE=1`, and the Makefile unexports
  `LOOM_PULSE_REDIS_ADDR` for every other target. Pub/sub is server-wide, so
  packages run with `-p 1`. `ci-local` excludes this tier because pre-push must
  not need Docker.
- Keep miniredis limitations explicit with `Server.Real()` assertions. They
  do not represent support for older Redis versions. Tests that need miniredis
  clock control need a wall-clock path on the supported real server.
- `pulse/internal/rmapstate` owns generation-candidate injection, Lua protocol
  admission and mutation publication for rmap and every atomic Pool map writer.
  Declare each mutated map key before a script's body: Redis Lua errors do not
  roll earlier stream/owner writes back. Keep the generation, exact revision,
  reset/delete recovery markers and hash TTL together; do not copy publication
  code into Pool or add persistent counters for ephemeral maps.
  The rmap run goroutine alone applies contiguous deltas, publishes snapshots and
  handles causal post-write observation requests. Gaps, different generations,
  reconnect and periodic reconciliation share that owner. Local reads never hold
  network locks; finite borrowed Redis operations and lifecycle cancellation stay
  in force. Keep `pulse/rmap/tla/replica_authority`, native expiry/loss controls and
  Pool ownership/dispatch/scheduler consumers aligned. Mixed protocol writers
  require a coordinated restart; no old decoder or consumer repair path.
- `rmap.Map.notifySubscribers` alone merges pending subscriber kinds for live
  updates and reconnect replay. Drain and combine under the map lock, keeping
  Reset > Delete > Change local to each subscription. The sole publisher cannot
  lose the emptied slot to a receiver; subscription removal shares the lock and
  final closure remains owned by the run goroutine. Keep the bounded notification
  precedence model and actual scheduler consumer regression aligned; do not patch
  scheduler polling or change Reader/Sink shutdown to repair this channel.
- Pool protocol admission atomically excludes live incompatible members, advances
  stopped protocol 3 state to marker 4 and registers the new heartbeat. Never retain
  old publication paths; reject protocol 2, malformed and future markers. Preserve
  business state and TTL during the coordinated upgrade. The admission model covers
  both orders of a concurrent old/new join.
- Pool protocol 4 ownership lives in plain Redis hashes (`owners` and
  `owner-epochs`). Claim and release scripts update ownership, job indexes,
  and payloads together with rmap revision notifications. Never perform a
  per-job write without checking the owning worker and epoch. Cleanup checks
  its lock token and the Redis-time heartbeat in the same script that releases
  and requeues jobs. Lost release replies stay pending locally; never restart
  a handler on the assumption that Redis rejected its release.
- Keep heartbeat I/O and resume verification independent of the lease monitor.
  Redis operations may hold the ownership lock but never the handler lock
  needed by fencing. Distinguish a changed owner/epoch from an expired lease
  whose ownership record remains; the latter must retain paused work for retry.
  Acquire the ownership lock before the handler lock when both are required.
  Record renewal request start times, never delayed reply times. Resume must check
  the current owner, epoch, registration, and Redis lease without creating
  ownership. A fenced handler already stopped successfully must not receive
  another Stop during release or eviction.
- Reconcile job placement periodically as well as on worker-map updates.
  Membership can arrive before a joining heartbeat or an already-routed start;
  heartbeat notifications alone miss the latter case. Keep the bounded
  `pulse/pool/tla/JoinRebalance.tla` model and watcher regressions paired with
  real-Redis migration coverage when changing these triggers.
- Pool protocol 4 retains the incarnation/cutoff envelope to start/stop events.
  Admission allocates incarnation from the retained per-key epoch counter;
  requeue/orphan/dead-worker recovery preserve it. Worker claim and stop derive
  eligibility from the shared Redis ordering, never producer membership.
  Scheduler publication owns authoritative intent before I/O. Issuance atomically
  compares revision, allocates/persists its first token and queues its delivery;
  reconciliation retries reuse token/cutoff. Every authored Start publishes a new
  revision even for identical key/payload; do not confuse new commands with stored
  retries. Repeated pending stops retain their cutoff. Completion compares
  revision+token before deleting stops or recording completed admission. Do not restore post-success Set,
  replica Keys-based StopAll, or deletion on enqueue success. Generation survives
  Reset; pending admitted work remains eligible after ErrScheduleStop.
  Keep `SchedulerIntent.tla` and its direct/native Redis controls aligned.
- Before upgrading older protocols, end/reset old producer ledgers and complete
  old-binary pool Shutdown after draining/stopping work. Close alone preserves
  incompatible pending operations. Registration/version admission are atomic with
  the initial heartbeat; reject persisted older markers and live incompatible
  nodes. No backfill or old-wire fallback. Retain epoch/incarnation/cutoff and
  producer-generation counters across teardown; read incremented tokens as exact
  decimal strings, not Lua floating-point values.
- `pulse/pool/redis_semantics_test.go` pins the stream behaviors the pool
  scripts rely on: single-id `XPENDING`, `XINFO GROUPS` fields, `XADD MAXLEN ~`
  in Lua, pending entries of deleted ids under `XAUTOCLAIM`, and script
  atomicity under concurrent claims.

Use repository gates rather than duplicating their logic:

```bash
go fmt ./...
make lint
make test
make coverage-ratchet         # protected consumer-aware boundaries
make test-ci                  # full root suite + scoped ratchet, without duplicate tests
make openapi-contract          # OpenAPI work
make generated-code-quality    # generated Go/output work
make test-testdata-compile     # all exported design fixtures: gen, example, build, vet
make integration-test          # transport behavior
make test-pulse-redis          # pulse work, pinned latest stable Redis (Docker)
./check.sh --full              # full repository verification
```

The checked-in floors in `coverage/baselines.json` protect evaluated-design
semantics, shared service codegen, HTTP/gRPC/JSON-RPC codegen, and the shared
OpenAPI pipeline. `make coverage-baseline` rewrites them from the current
consumer-aware profile. Treat any reduction as an explicit reviewed contract
change and document its reason; aggregate coverage remains an inspection
artifact, not the ratchet.

`make ci` and `make ci-local` use `test-ci`: each root package runs once
with race detection, shuffled order and atomic coverage. Do not chain the
standalone `test-race` target after it. Protected floors still use only the
configured consumers; remaining packages cannot inflate the ratchet.

GitHub CI distributes that suite with `test-ci-lane` and aggregates it with
`test-ci-merge`. HTTP and generator each use complementary `-run` and `-skip`
filters on top-level test names. Other lanes run complete packages.
`scripts/coveragecheck/lanes.go` owns the exhaustive partition. Aggregation requires every lane's successful result,
matching lane, source revision, configuration and package inventory before enforcing
the floors and publishing `cover.out`. Keep the workflow matrix aligned with
`suiteLanes`. Standalone `test`, `test-race` and `coverage-ratchet` remain useful
for local iteration. Generated-design, contract and integration tiers retain
their separate checks.

## Local and Remote Source Modes

HTTP and JSON-RPC temp-module tests share a worktree-local source selector:

```bash
make loom-local
make loom-remote
make loom-status
```

- Use local mode, or set `LOOM_DIR=/absolute/path`, while testing unpushed
  framework changes.
- Use remote mode for pushed-commit reproducibility.
- The source-mode marker is untracked worktree state; do not commit it.
- A pre-push check cannot fetch the commit being pushed for the first time. Use
  local mode for that push, then restore remote mode afterward.
- External temp modules must pin a pushed GitHub commit in reproducible CI.

Temp-copy regeneration tests for checked-in fixtures are intentionally
local-only and should rewrite the copied fixture's `replace` directive to the
current repository root before invoking `loom gen`.

## Race Suite Execution

`make test-race` runs the full root-module suite for focused race validation.
CI combines race, count=1, per-lane shuffle and coverage in `test-ci-lane`
so generated applications are not rebuilt by a second root-suite invocation.
The distributed-suite regression executes real miniature Go packages, including
race-only tests, and verifies exactly-once execution and aggregation failures.

Generated contract tests should share module setup and compiler invocations
when their dependencies agree. `TestRequestBodyContractsGenerated` keeps six
body designs in separate namespaces inside one module and runs every original
runtime harness. Keep assertions for malformed input, payload state, service
invocation, CLI behavior and streaming failures when consolidating fixtures.
A compile-only test can be retired when the exported-design corpus exercises
that exact design through generation, example generation, build and vet.

## Exported Design Compile Corpus

`make test-testdata-compile` discovers exported zero-argument design functions
and function-valued variables from the five testdata packages (service, HTTP,
gRPC, JSON-RPC, and expr). It uses `loomsource.Resolve`, runs `loom gen` (including
protoc) and `loom example` in isolated temporary modules, then tidies, builds and
vets the complete module. Cases share Go caches; `TESTDATA_PARALLEL` bounds
concurrent modules (default 2). `TESTDATA_RUN` selects a domain or design.

The ordinary unit tier checks discovery and the expectation manifest; the full
corpus is a separate CI matrix and part of `ci-local`. Read
`internal/testdatacompile/README.md` before adding an expected failure. Never
accept an unexpected failure by silently skipping a design. Expected validation
errors need an exact case and diagnostic; generator/build failures need a GitHub
issue. A fixed case must have its stale expectation removed.

## Integration Process Ownership

HTTP, JSON-RPC and exported-design compile harness subprocesses use
`internal/testprocess`. On Unix, a separate process-group guardian observes a
parent-owned pipe, so test timeout
panics and parent termination clean up servers, CLIs and build subprocesses.
Do not bypass the wrapper execution methods or detach descendants from their
process group. JSON-RPC CLI calls also enforce a 30-second deadline. The
`internal/testprocess/tla` model records the ownership protocol and its bounds.
Windows retains standard `os/exec` behavior; integration suites remain Unix-only.

## Fixture Contracts

Treat these as regression surfaces, not demos:

- `http/integration_tests/fixtures/ticktock`
- `jsonrpc/integration_tests/fixtures/ticktock`
- `jsonrpc/integration_tests/fixtures/mixedtick`

The mixedtick fixture covers the shared unary/SSE server and retains exact-tree
regeneration checks before its mounted scenarios. Include it when a change affects
that generated branch. Params-decoding error scenarios need an ordinary typed
payload member; an envelope-ID-only payload does not exercise params decoding.
Keep wrong-member-type inputs as valid JSON objects and preserve request ID,
error code and SSE message-event assertions alongside supplied/omitted controls.

The checked-in JSON-RPC ticktock fixture covers POST-initiated SSE. The raw
`events/stream` GET listener is covered by
`jsonrpc/integration_tests/tests/sse_get_listener_test.go`, which regenerates a
temporary listener variant. Extend the test matching the branch being changed.

## Documentation Ownership

- Public user behavior belongs under `docs/`.
- Update the consumer `loom` skill only when users must design, generate, wire,
  or reason about their applications differently.
- Framework architecture, contributor workflow, source-mode behavior, and
  internal invariants belong in this skill or `AGENTS.md`, not the consumer
  skill.
- Active framework plans belong under `roadmap/`; remove obsolete temporary
  plans when their durable guidance has moved to docs or skills.
- Update `references/repo-map.md` when framework ownership or navigation
  changes.

## Completion

Before handoff:

1. format touched Go files with the selected Go 1.27 toolchain
2. run proportionate direct and broad gates
3. regenerate every intentionally affected checked-in fixture
4. inspect `git diff --check` and `git status --short`
5. preserve unrelated and worktree-local files
6. commit and push unless the user explicitly asks to stop short

When the change affects public usage, report both the implementation location
and the updated user-facing guide. For internal-only work, do not burden the
consumer skill with contributor detail.

## References

- `references/repo-map.md`
- [Formal models and proof maintenance](references/formal-models.md)
- repository `AGENTS.md`
- `roadmap/`
- `docs/`

Response observation, clue HTTP logging and Debug share `transport.CaptureResponse`.
Capture state is separate from the writer; `httpsnoop.Wrap` owns conditional
interface forwarding. Loom hooks own status commit and byte-count policy,
including informational responses, upgrades, flushes and I/O fast paths. Do not
add transport-local forwarding wrappers. Debug opts into bounded body retention
through WithResponseBodyCapture; ordinary metrics consumers retain no body.
WithResponseHeaderCapture retains a detached first-commit snapshot only when
headers remain stable across forwarding. Opaque first ReadFrom and changed
metadata are unavailable; Debug omits ambiguous body previews. Do not infer a
wire commit from source reads or reuse final mutable headers. Keep metadata
ordering counterexamples and runtime controls aligned in the response model.
Capture only accepted bytes, trim ReadFrom lookahead to its returned count, and
discard oversized previews with an explicit omission marker. Body snapshots are
detached and synchronized; writer concurrency remains the caller's responsibility.
Request and client response read observation lives in `transport.CaptureBodyReads`; it shares the
private bounded-retention primitive with response capture but forwards each Read
and Close unchanged. Never hold its snapshot lock across underlying I/O or drain
to finish a diagnostic. Debug snapshots at handler return, marking non-EOF
captures incomplete. Downstream request-size-policy probe reads count as consumed
bytes when Debug wraps that policy. Nil and http.NoBody stay unchanged. Keep the
[request observation model](../../../observability/transport/tla/request_capture/README.md)
aligned with errors, concurrent Close and unfinished-upload runtime controls.
Client Debug retains exchange-owned request/response metadata and immutable request
preview, and observes response bodies with this same read owner. Completion logs
once per exchange at EOF or caller Close, never via mutable latest-request state.
`Fprint` only snapshots; partial structured previews are omitted. Close forwards
first and may snapshot before an in-flight read returns. Do not add draining or
response replay to make diagnostics appear earlier. Keep `http/tla/client_debug_response`
and its timing/error/redaction tests aligned. Client request prefix/GetBody capture
remains a separate existing policy.
Diagnostic masking lives in `observability/diagnostics`, shared by client and
server Debug and clue access-log URLs. Its constructor copies public field sets
into an immutable policy. Missing Content-Type uses JSON preview masking, matching
the built-in HTTP decoders; malformed or incomplete default-JSON previews are
omitted. JSON credential names conservatively fold Unicode case and ignore
dashes/underscores, including authored `case:ignore` aliases without changing
decoder acceptance or requiring new generated metadata. Opaque URL previews are
omitted, clearing alternate raw paths as well; opaque queries/userinfo cannot be
safely masked through parsed URL fields. Access-log options snapshot at option construction and
compose immutable policies without mutating requests. The shared HTTP example
base selects generated Fields for the current server's HTTP and JSON-RPC services;
the JSON-RPC extension inherits that configuration. Do not duplicate credential
inference or add policy separately to each transport's example renderer.
Project credential source identity from `HTTPEndpointExpr.CredentialBindings`,
including explicit duplicate wire operations; never re-infer security in a
transport renderer. Prepared body fields derive JSON/form names from the actual
representation tag owner. Emit service metadata once for application wiring and
selected example CLI policies. Whole-body/path omission, route-variable masking,
and unsupported credential body codecs must not leave alternate previews leaking.
Keep the [redaction model](../../../observability/diagnostics/tla/redaction/README.md)
aligned with delayed completion, custom mapped roles, wire preservation and
ordinary visibility tests. No metadata is emitted for ordinary/disabled services.
The callback-scoped httpsnoop metrics
API does not match the independently started/ended request observer lifecycle.

## Release Ownership

`internal/release` owns immutable-source publication through
`.github/workflows/release.yml`. The workflow has manual alpha, scheduled alpha,
and explicit stable-promotion entry points sharing one concurrency group.
`make release` only dispatches it. Exact-source CI and the aggregate release
eligibility job replace local release preflight; publication never edits source
or main. See the release skill for retries and completion requirements.

`pkg.Version` derives the Loom module version from Go build metadata; local
checkouts and replacements have the explicit `(devel)` identity. `Major` is the
module API namespace, not a mutable release stamp. Fixture manifests record the
locally built generator identity and retain their design digests. Documentation
pins are curated together against the recommendation in `docs/_index.md`,
independently of release tags. Change `internal/release/train.json` deliberately
when starting the next train after stable promotion.

### Stream observation ownership

`transport.StreamObserver` retains immutable connection/operation identity and at
most one pending opening and closing record. SSE commitment and WebSocket release
feed that owner; drain outside every runtime or generated wrapper lock. Failures
and logical suppression stay synchronous, never enter a growing queue. Explicit
server WebSocket construction installs observation; outgoing clients remain
neutral. JSON-RPC wrappers retain per-envelope bindings across later dispatch and
per-call contexts. JSON-RPC WebSocket parse failures, invalid envelopes and
unsupported methods fail the existing connection-level RequestObserver with
their established reason. Preserve protocol errors, valid notification response
suppression and connection reuse; never create a lifecycle per frame or turn a
request rejection into a connection failure. Keep the notification-completion
model's request-local versus terminal distinction aligned with socket tests.
`SSEStreamWriter.ClaimFailure` owns the generated HTTP endpoint-failure
transition: under the writer lock, snapshot `started` and close admission only.
Do not inspect cancellation, replace causes, publish bytes or dispatch observers
there. Both HTTP SSE failure branches claim before `HandlerLifecycle` routing;
its capture check and ordinary encoder fallback remain unchanged. Keep `End`'s
unconditional close recording/drain and panic precedence, including after a
claim. Public `Started` remains an observation, not an admission operation.
`SSEStreamWriter.Complete` owns final admission, encoding and
write/close; generated wrappers must not recreate terminal flags/locking. Retain
only view-selection locks, sampled before I/O. Handler `End` preserves original
panic precedence. Keep the bounded observation/terminal model, actual generated
reentry tests and background-release timing limitation aligned.
