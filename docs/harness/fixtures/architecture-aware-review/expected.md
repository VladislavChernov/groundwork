# Expected architecture-context findings

Broken bundle MUST receive a finding with rule ID
`architecture-context-recorded`, because it introduces a layer and dependency
boundary without architecture context. Unchanged bundle MUST NOT receive a
finding for missing ADR because it explicitly declares
`Architecture context: unchanged`.
