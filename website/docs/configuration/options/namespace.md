# Namespace options

Namespace options contain the configuration used by Chainsaw to allocate a namespace for each test.

## Supported elements

| Element | Default | Description |
|---|---|---|
| `name` | | Name defines the namespace to use for tests. If not specified, every test will execute in a random ephemeral namespace unless the namespace is overridden in a the test spec. |
| `createInAllClusters` | `false` | Create namespaces in every cluster registered at the time Chainsaw sets up the namespace. |
| `template` | | Template defines a template to create the test namespace. |

For a suite-wide namespace set with `namespace.name` or `--namespace`, register the clusters in the configuration or on the command line. For a test with its own namespace, clusters registered in the test's `spec.clusters` are also included. Clusters registered later by a step or operation are outside namespace setup.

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
