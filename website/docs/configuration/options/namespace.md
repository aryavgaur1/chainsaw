# Namespace options

Namespace options contain the configuration used by Chainsaw to allocate a namespace for each test.

## Supported elements

| Element | Default | Description |
|---|---|---|
| `name` | | Name defines the namespace to use for tests. If not specified, every test will execute in a random ephemeral namespace unless the namespace is overridden in a the test spec. |
| `createInAllClusters` | `false` | Create each test namespace in every cluster registered before that test's namespace is set up. Clusters registered only by later steps are not included. |
| `template` | | Template defines a template to create the test namespace. |

## Configuration

### With file

```yaml
apiVersion: chainsaw.kyverno.io/v1alpha2
kind: Configuration
metadata:
  name: example
spec:
  namespace:
    name: foo
    createInAllClusters: true
    template:
      metadata:
        annotations:
          from-config-file: hello
```

### With flags

!!! note
    The `template` element can't be configured with flags.

```bash
chainsaw test --namespace foo --namespace-all-clusters
```
