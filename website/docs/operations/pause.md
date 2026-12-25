# Pause

The `pause` operation stops test execution until you press Enter. Use it while debugging a test to inspect resources between operations. Run the test interactively; if standard input closes before you press Enter, the operation fails.

If any selected test uses `pause`, Chainsaw runs the suite one test at a time, even when parallel execution is configured.

## Example

```yaml
apiVersion: chainsaw.kyverno.io/v1alpha1
kind: Test
metadata:
  name: inspect-state
spec:
  steps:
  - try:
    - pause: {}
```
