# Distributed suite ownership

Run explicitly with Lean 4.35.0 from the repository root:

```sh
lean scripts/coveragecheck/lean/Suite.lean
```

Each top-level test has one lane owner. Acceptance requires a successful
result from every required lane for the selected source. Excluded consumers
cannot inflate a protected boundary. Race and coverage observe the same test
execution.

The model establishes the following properties.

- `every_test_has_owner` assigns each test to its selected lane.
- `no_duplicate_owner` requires two claimed owners of one test to be equal.
- `complementary_filters` covers both outcomes of a name match exactly once.
- `accepted_is_complete` requires every expected lane to succeed.
- `excluded_consumer_cannot_inflate` preserves the floor when only excluded
  observations change.

The model covers `packageLane`, `laneSelection`, `runLane`, `mergeSuite` and
the selected-versus-remaining coverage split. `TestDistributedSuite` executes a
miniature repository and checks discovery, ownership, successful aggregation,
rejected source/config/inventory mismatches and a failed retry. The existing
suite regression checks the consumer boundary and test failures.

The proof assumes a fixed inventory and immutable source, successful results
truthfully represent executed tests, and atomic coverage reports observations
correctly. It does not establish Go compiler correctness, GitHub artifact
transport or infrastructure availability. No proof execution belongs in CI,
hooks, default tests or release eligibility.
