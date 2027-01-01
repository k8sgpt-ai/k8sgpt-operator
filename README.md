<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./images/banner-white.png" width="600px;">
  <img alt="Text changing depending on mode. Light: 'So light!' Dark: 'So dark!'" src="./images/banner-black.png" width="600px;">
</picture>
<br/>

[![Artifact Hub](https://img.shields.io/endpoint?url=https://artifacthub.io/badge/repository/k8sgpt)](https://artifacthub.io/packages/search?repo=k8sgpt)
[![FOSSA Status](https://app.fossa.com/api/projects/git%2Bgithub.com%2Fk8sgpt-ai%2Fk8sgpt-operator.svg?type=shield)](https://app.fossa.com/projects/git%2Bgithub.com%2Fk8sgpt-ai%2Fk8sgpt-operator?ref=badge_shield)

---

> [!IMPORTANT]
> ## Auto-remediation is here — now with a real safety gate
>
> K8sGPT Operator can now repair selected Kubernetes workload image failures automatically. A real live end-to-end run has validated the full path: an AI provider analyzed an `ImagePullBackOff`, the operator generated a one-image repair, Kubernetes rolled out the corrected Deployment, and the `Mutation` reached `Successful`.
>
> This is deliberately **alpha and opt-in**. The LLM never receives write authority: the operator re-fetches the object, calculates the semantic JSON patch itself, allows exactly one approved image path, dry-runs it with the Kubernetes API server, and rejects stale, broad, or unsafe proposals. Owned Pod findings are repaired through their selected owning workload, so changes update desired state rather than an ephemeral Pod.
>
> Get started with [Auto Remediation](./AUTO_REMEDIATION.md) and choose the provider configuration that fits your environment.

<img src="./images/auto-remediation-flow.svg" alt="Animated auto-remediation flow from image-pull failure through DeepSeek, policy gate, Kubernetes rollout, and verification" width="100%" />

This Operator is designed to enable [K8sGPT](https://github.com/k8sgpt-ai/k8sgpt/) within a Kubernetes cluster.
It will allow you to create a custom resource that defines the behaviour and scope of a managed K8sGPT workload. Analysis and outputs will also be configurable to enable integration into existing workflows.

<img src="images/demo2.gif" width="600px;"/>

## Installation

```
helm repo add k8sgpt https://charts.k8sgpt.ai/
helm repo update
helm install release k8sgpt/k8sgpt-operator -n k8sgpt-operator-system --create-namespace
```

## Auto-remediation quick start

Enable auto-remediation in a `K8sGPT` resource alongside your chosen AI backend and Secret. Provider setup remains independent from the remediation policy; the operator applies the same safeguards to every backend.

```sh
kubectl apply -n k8sgpt-operator-system \
  -f config/samples/autoremediation/valid_k8sgpt_remediation_sample.yaml
```

For provider-specific manifests, see the [sample configurations](./config/samples/). Read [Auto Remediation](./AUTO_REMEDIATION.md) for the policy model, supported workload types, audit fields, and operational limits before enabling it.

## Run the example

1. Install the operator from the [Installation](#installation) section.

2. Create secret:

```sh
kubectl create secret generic k8sgpt-sample-secret --from-literal=openai-api-key=$OPENAI_TOKEN -n k8sgpt-operator-system
```

3. Apply the K8sGPT configuration object:

```sh
kubectl apply -f - << EOF
apiVersion: core.k8sgpt.ai/v1alpha1
kind: K8sGPT
metadata:
  name: k8sgpt-sample
  namespace: k8sgpt-operator-system
spec:
  ai:
    enabled: true
    model: gpt-4o-mini
    backend: openai
    secret:
      name: k8sgpt-sample-secret
      key: openai-api-key
    # backOff:
    #  enabled: false
    #  maxRetries: 5
    # anonymized: false
    # language: english
    # proxyEndpoint: https://10.255.30.150 # use proxyEndpoint to setup backend through an HTTP/HTTPS proxy
  noCache: false
  repository: ghcr.io/k8sgpt-ai/k8sgpt
  version: v0.4.32
  #integrations:
  # trivy:
  #  enabled: true
  #  namespace: trivy-system
  # filters:
  #   - Ingress
  # sink:
  #   type: slack
  #   webhook: <webhook-url> # use the sink secret if you want to keep your webhook url private
  #   secret:
  #     name: slack-webhook
  #     key: url
  #extraOptions:
  #   backstage:
  #     enabled: true
EOF
```

> [!NOTE]
> When data in the AI Secret referenced by `spec.ai.secret` changes, the operator automatically rolls the K8sGPT Deployment so the updated credentials are picked up. A manual restart is not required.
>
> The rollout is triggered by changes to any data key in the referenced Secret, not only the key specified by `spec.ai.secret.key`. Changes to Secret labels or annotations do not trigger a rollout.

4. Once the custom resource has been applied the K8sGPT-deployment will be installed and
   you will be able to see the Results objects of the analysis after some minutes (if there are any issues in your cluster):

```bash
❯ kubectl get results -n k8sgpt-operator-system -o json | jq .
{
  "apiVersion": "v1",
  "items": [
    {
      "apiVersion": "core.k8sgpt.ai/v1alpha1",
      "kind": "Result",
      "spec": {
        "details": "The error message means that the service in Kubernetes doesn't have any associated endpoints, which should have been labeled with \"control-plane=controller-manager\". \n\nTo solve this issue, you need to add the \"control-plane=controller-manager\" label to the endpoint that matches the service. Once the endpoint is labeled correctly, Kubernetes can associate it with the service, and the error should be resolved.",
```

## Monitor multiple clusters

The `k8sgpt.ai` Operator allows monitoring multiple clusters by providing a `kubeconfig` value.

This feature could be fascinating if you want to embrace Platform Engineering such as running a fleet of Kubernetes clusters for multiple stakeholders.
Especially designed for the Cluster API-based infrastructures, `k8sgpt.ai` Operator is going to be installed in the same Cluster API management cluster:
this one is responsible for creating the required clusters according to the infrastructure provider for the seed clusters.

Once a Cluster API-based cluster has been provisioned a `kubeconfig` according to the naming convention `${CLUSTERNAME}-kubeconfig` will be available in the same namespace:
the conventional Secret data key is `value`, this can be used to instruct the `k8sgpt.ai` Operator to monitor a remote cluster without installing any resource deployed to the seed cluster.

```
$: kubectl get clusters
NAME              PHASE         AGE   VERSION
capi-quickstart   Provisioned   8s    v1.28.0

$: kubectl get secrets
NAME                         TYPE     DATA   AGE
capi-quickstart-kubeconfig   Opaque   1      8s
```

> **A security concern**
>
> If your setup requires the least privilege approach,
> a different `kubeconfig` must be provided since the Cluster API generated one is bounded to the `admin` user which has `clustr-admin` permissions.

Once you have a valid `kubeconfig`, a `k8sgpt` instance can be created as it follows.

```yaml
apiVersion: core.k8sgpt.ai/v1alpha1
kind: K8sGPT
metadata:
  name: capi-quickstart
  namespace: k8sgpt-operator-system
spec:
  ai:
    anonymized: true
    backend: openai
    language: english
    model: gpt-4o-mini
    secret:
      key: api_key
      name: my_openai_secret
  kubeconfig:
    key: value
    name: capi-quickstart-kubeconfig
```

Once applied the `k8sgpt.ai` Operator will create the `k8sgpt.ai` Deployment by using the seed cluster `kubeconfig` defined in the field `/spec/kubeconfig`.

The resulting `Result` objects will be available in the same Namespace where the `k8sgpt.ai` instance has been deployed,
accordingly labelled with the following keys:

- `k8sgpts.k8sgpt.ai/name`: the `k8sgpt.ai` instance Name
- `k8sgpts.k8sgpt.ai/namespace`: the `k8sgpt.ai` instance Namespace
- `k8sgpts.k8sgpt.ai/backend`: the AI backend (if specified)

Thanks to these labels, the results can be filtered according to the specified monitored cluster,
without polluting the underlying cluster with the `k8sgpt.ai` CRDs and consuming seed compute workloads,
as well as keeping confidentiality about the AI backend driver credentials.

> In case of missing `/spec/kubeconfig` field, `k8sgpt.ai` Operator will track the cluster on which has been deployed:
> this is possible by mounting the provided `ServiceAccount`.

## Distributed Cache

<details>

<summary>Interplex cache</summary>

[Interplex](https://github.com/interplex-ai/interplex.git) is a caching system designed to work over RPC and optimised for K8sGPT. This cache can be installed without any credentials in your local cluster as part of your normal helm install.

1. Install K8sGPT Operator with Interplex

```
helm install release k8sgpt/k8sgpt-operator -n k8sgpt-operator-system --create-namespace --set interplex.enabled=true
```

2. Create the secret for your AI backend (_in this example we use OPENAI_):
```
kubectl create secret generic k8sgpt-sample-secret --from-literal=openai-api-key=$OPENAI_TOKEN -n k8sgpt-operator-system
```

3. Point your K8sGPT Custom resource to the interplex cache: (match the helm release name with the cache prefix e.g., myrelease-interplex-service:8084)

```
  kubectl apply -f - << EOF
  apiVersion: core.k8sgpt.ai/v1alpha1
  kind: K8sGPT
  metadata:
    name: k8sgpt-sample
    namespace: k8sgpt-operator-system
  spec:
    ai:
      enabled: true
      model: gpt-4o-mini
      backend: openai
      secret:
        name: k8sgpt-sample-secret
        key: openai-api-key
    noCache: false
    remoteCache:
      interplex:
        endpoint: release-interplex-service:8084
    repository: ghcr.io/k8sgpt-ai/k8sgpt
    version: v0.4.32
  EOF
```

</details>

## Remote Cache

<details>

<summary>Azure Blob storage</summary>

1. Install the operator from the [Installation](#installation) section.

2. Create secret:

```sh
kubectl create secret generic k8sgpt-sample-cache-secret --from-literal=azure_client_id=<AZURE_CLIENT_ID>  --from-literal=azure_tenant_id=<AZURE_TENANT_ID> --from-literal=azure_client_secret=<AZURE_CLIENT_SECRET> -n k8sgpt-
operator-system
```

3. Apply the K8sGPT configuration object:

```
kubectl apply -f - << EOF
apiVersion: core.k8sgpt.ai/v1alpha1
kind: K8sGPT
metadata:
  name: k8sgpt-sample
  namespace: k8sgpt-operator-system
spec:
  ai:
    model: gpt-4o-mini
    backend: openai
    enabled: true
    secret:
      name: k8sgpt-sample-secret
      key: openai-api-key
  noCache: false
  repository: ghcr.io/k8sgpt-ai/k8sgpt
  version: v0.4.32
  remoteCache:
    credentials:
      name: k8sgpt-sample-cache-secret
    azure:
      # Storage account must already exist
      storageAccount: "account_name"
      containerName: "container_name"
EOF
```

</details>

<details>

<summary>S3</summary>

1. Install the operator from the [Installation](#installation) section.

2. Create secret:

```sh
kubectl create secret generic k8sgpt-sample-cache-secret --from-literal=aws_access_key_id=<AWS_ACCESS_KEY_ID>  --from-literal=aws_secret_access_key=<AWS_SECRET_ACCESS_KEY> -n k8sgpt-
operator-system
```

3. Apply the K8sGPT configuration object:

```
kubectl apply -f - << EOF
apiVersion: core.k8sgpt.ai/v1alpha1
kind: K8sGPT
metadata:
  name: k8sgpt-sample
  namespace: k8sgpt-operator-system
spec:
  ai:
    model: gpt-4o-mini
    backend: openai
    enabled: true
    secret:
      name: k8sgpt-sample-secret
      key: openai-api-key
  noCache: false
  repository: ghcr.io/k8sgpt-ai/k8sgpt
  version: v0.4.32
  remoteCache:
    credentials:
      name: k8sgpt-sample-cache-secret
    s3:
      bucketName: foo
      region: us-west-1
EOF
```

</details>

## Other AI Backend Examples

<details>

<summary>AzureOpenAI</summary>

1. Install the operator from the [Installation](#installation) section.

2. Create secret:

```sh
kubectl create secret generic k8sgpt-sample-secret --from-literal=azure-api-key=$AZURE_TOKEN -n k8sgpt-operator-system
```

3. Apply the K8sGPT configuration object:

```
kubectl apply -f - << EOF
apiVersion: core.k8sgpt.ai/v1alpha1
kind: K8sGPT
metadata:
  name: k8sgpt-sample
  namespace: k8sgpt-operator-system
spec:
  ai:
    enabled: true
    secret:
      name: k8sgpt-sample-secret
      key: azure-api-key
    model: gpt-4o-mini
    backend: azureopenai
    baseUrl: https://k8sgpt.openai.azure.com/
    engine: llm
  noCache: false
  repository: ghcr.io/k8sgpt-ai/k8sgpt
  version: v0.4.32
EOF
```

</details>

<details>

<summary>Annotating the K8sGPT ServiceAccount</summary>

`spec.serviceAccountAnnotations` adds annotations to the ServiceAccount that the
operator creates for the K8sGPT workload when dynamic RBAC is enabled (the
default). Use it for cloud workload identity integrations that read their
configuration from ServiceAccount annotations, such as AWS IRSA
(`eks.amazonaws.com/role-arn`) or Azure Workload Identity
(`azure.workload.identity/client-id`).

```yaml
apiVersion: core.k8sgpt.ai/v1alpha1
kind: K8sGPT
metadata:
  name: k8sgpt-sample
  namespace: k8sgpt-operator-system
spec:
  serviceAccountAnnotations:
    eks.amazonaws.com/role-arn: arn:aws:iam::123456789012:role/k8sgpt-role
  ai:
    enabled: true
    model: anthropic.claude-3-sonnet-20240229-v1:0
    region: eu-west-2
    backend: amazonbedrock
  noCache: false
  repository: ghcr.io/k8sgpt-ai/k8sgpt
  version: v0.4.32
```

When dynamic RBAC is disabled (`dynamicRBAC.enabled=false`), the operator does
not create the ServiceAccount; annotate the static Helm-managed `k8sgpt`
ServiceAccount through `k8sgpt.serviceAccountAnnotations` in the chart values
instead.

</details>

<details>

<summary>Azure OpenAI with Entra Workload Identity</summary>

Azure Workload Identity removes the need to store an Azure OpenAI API key in a
Kubernetes Secret. The operator can annotate the K8sGPT ServiceAccount, label
the K8sGPT pod for the workload identity webhook, and project a federated token
into the pod.

Prerequisites:

- The cluster must run the [Azure Workload Identity webhook](https://azure.github.io/azure-workload-identity/docs/installation.html)
  (AKS with OIDC issuer and workload identity enabled).
- A user-assigned managed identity with access to the Azure OpenAI resource.
- A federated identity credential whose subject is the K8sGPT ServiceAccount.
  When dynamic RBAC is enabled (the default), the operator creates the
  ServiceAccount as `k8sgpt-<namespace>`; with `dynamicRBAC.enabled=false`, the
  static ServiceAccount is `k8sgpt` in the release namespace.

```yaml
apiVersion: core.k8sgpt.ai/v1alpha1
kind: K8sGPT
metadata:
  name: k8sgpt-sample
  namespace: k8sgpt-operator-system
spec:
  serviceAccountAnnotations:
    azure.workload.identity/client-id: <client-id>
    azure.workload.identity/tenant-id: <tenant-id>
  ai:
    enabled: true
    backend: azureopenai
    model: gpt-4o-mini
    baseUrl: https://k8sgpt.openai.azure.com/
    engine: llm
    azureAPIType: AZURE_AD
    azureWorkloadIdentity:
      enabled: true
      clientId: <client-id>
      tenantId: <tenant-id>
  noCache: false
  repository: ghcr.io/k8sgpt-ai/k8sgpt
  version: v0.4.32
```

`azureWorkloadIdentity.clientId` may be omitted when the
`azure.workload.identity/client-id` annotation is present. Do not set
`ai.secret` together with `azureWorkloadIdentity`: the operator rejects that
combination because the workload must not mix API-key and federated
credentials.

The operator renders the standard Azure Identity environment variables
(`AZURE_CLIENT_ID`, `AZURE_TENANT_ID`, `AZURE_FEDERATED_TOKEN_FILE`,
`AZURE_AUTHORITY_HOST`, left unset so webhook/SDK defaults and sovereign clouds are preserved) and a projected ServiceAccount token with audience
`api://AzureADTokenExchange`. It also defaults `azureAPIType` to `AZURE_AD`
when workload identity is enabled.

> **Limitation:** current k8sgpt releases read Azure credentials from the
> `K8SGPT_PASSWORD` API key and do not yet call `DefaultAzureCredential` or
> exchange the projected token themselves. This operator slice provisions the
> Kubernetes identity wiring, but passwordless token exchange becomes fully
> end-to-end only with a k8sgpt runtime that supports Azure Workload Identity:
> the runtime side is [k8sgpt-ai/k8sgpt#2102](https://github.com/k8sgpt-ai/k8sgpt/pull/2102),
> still open. Once a release contains it, use that version in `spec.version`
> and drop this note.

</details>

<details>

<summary>Amazon Bedrock</summary>

1. Install the operator from the [Installation](#installation) section.

2. When running on AWS, you have a number of ways to give permission to the managed K8sGPT workload to access Amazon Bedrock.

- Grant access to Bedrock using the Kubernetes Service Account. This is the [best practices method for assigning permissions to Kubernetes Pods](https://aws.github.io/aws-eks-best-practices/security/docs/iam/#identities-and-credentials-for-eks-pods). There are a few ways to do this:
  - On Amazon EKS, using [EKS Pod Identity](https://docs.aws.amazon.com/eks/latest/userguide/pod-identities.html)
  - On Amazon EKS, using [IAM Roles for Service Accounts (IRSA)](https://docs.aws.amazon.com/eks/latest/userguide/iam-roles-for-service-accounts.html)
  - On self-managed Kubernetes, using IAM Roles for Service Accounts (IRSA) with the [Pod Identity Webhook](https://github.com/aws/amazon-eks-pod-identity-webhook)
- Grant access to Bedrock using AWS credentials in a Kubernetes Secret. Note this goes [against AWS best practices](https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html#bp-workloads-use-roles) and should be used with caution.

To grant access to Bedrock using a Kubernetes Service account, create an IAM role with Bedrock permissions. An example policy is included below:

```
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
        "bedrock:InvokeModel",
        "bedrock:InvokeModelWithResponseStream"
      ],
      "Resource": "*"
    }
  ]
}
```

To grant access to Bedrock using AWS credentials in a Kubernetes secret you can create a secret:

```sh
kubectl create secret generic bedrock-sample-secret --from-literal=AWS_ACCESS_KEY_ID="$(echo $AWS_ACCESS_KEY_ID)" --from-literal=AWS_SECRET_ACCESS_KEY="$(echo $AWS_SECRET_ACCESS_KEY)" -n k8sgpt-operator-system
```

3. Apply the K8sGPT configuration object:

```
kubectl apply -f - << EOF
apiVersion: core.k8sgpt.ai/v1alpha1
kind: K8sGPT
metadata:
  name: k8sgpt-sample
  namespace: k8sgpt-operator-system
spec:
  ai:
    enabled: true
    secret:
     name: bedrock-sample-secret
    model: anthropic.claude-3-sonnet-20240229-v1:0
    region: eu-west-2
    backend: amazonbedrock
  noCache: false
  repository: ghcr.io/k8sgpt-ai/k8sgpt
  version: v0.4.32
EOF
```

</details>

<details>

<summary>LocalAI</summary>

1. Install the operator from the [Installation](#installation) section.

2. Follow the [LocalAI installation guide](https://github.com/go-skynet/helm-charts#readme) to install LocalAI. (_No OpenAI secret is required when using LocalAI_).

3. Apply the K8sGPT configuration object:

```sh
kubectl apply -f - << EOF
apiVersion: core.k8sgpt.ai/v1alpha1
kind: K8sGPT
metadata:
  name: k8sgpt-local-ai
  namespace: k8sgpt-operator-system
spec:
  ai:
    enabled: true
    model: ggml-gpt4all-j
    backend: localai
    baseUrl: http://local-ai.local-ai.svc.cluster.local:8080/v1
  noCache: false
  repository: ghcr.io/k8sgpt-ai/k8sgpt
  version: v0.4.32
EOF
```

Note: ensure that the value of `baseUrl` is a properly constructed [DNS name](https://kubernetes.io/docs/concepts/services-networking/dns-pod-service/#services) for the LocalAI Service. It should take the form: `http://local-ai.<namespace_local_ai_was_installed_in>.svc.cluster.local:8080/v1`.

1. Same as step 4. in the example above.

</details>

## K8sGPT Configuration Options

<details>

<summary>Analysis Interval</summary>
You can configure the interval between K8sGPT operator reconciliations by setting the `analysis.interval` field in the K8sGPT custom resource. This allows you to control how frequently the operator performs analysis of your cluster.

The interval should be specified in a format that can be parsed by Go's time.ParseDuration function (e.g., "30s", "1m", "2h"). If not specified, the default interval is 30 seconds.

Example configuration:

```sh
kubectl apply -f - << EOF
apiVersion: core.k8sgpt.ai/v1alpha1
kind: K8sGPT
metadata:
  name: k8sgpt-sample
  namespace: k8sgpt-operator-system
spec:
  ai:
    enabled: true
    model: gpt-4o-mini
    backend: openai
    secret:
      name: k8sgpt-sample-secret
      key: openai-api-key
  analysis:
    interval: "5m"  # Set analysis interval to 5 minutes
  noCache: false
  repository: ghcr.io/k8sgpt-ai/k8sgpt
  version: v0.4.32
EOF
```

</details>

<details>

<summary>ImagePullPolicy</summary>
The imagePullPolicy for K8SGPT container and the tag of the image affect when the kubelet attempts to pull (download) the specified image.

Refer to the official Kubernetes documentation for [more details](https://kubernetes.io/docs/concepts/containers/images/#image-pull-policy). 

Default: Always.
</details>

<details>

<summary>ImagePullSecrets</summary>
You can use custom k8sgpt image by modifying `repository`, `version`, `imagePullSecrets`.
`version` actually works as image tag.

```sh
kubectl apply -f - << EOF
apiVersion: core.k8sgpt.ai/v1alpha1
kind: K8sGPT
metadata:
  name: k8sgpt-sample
  namespace: k8sgpt-operator-system
spec:
  ai:
    enabled: true
    model: gpt-4o-mini
    backend: openai
    secret:
      name: k8sgpt-sample-secret
      key: openai-api-key
  noCache: false
  repository: sample.repository/k8sgpt
  version: sample-tag
  imagePullSecrets:
    - name: sample-secret
EOF
```

</details>

<details>

<summary>Resources</summary>
You can use custom k8sgpt container resource usage by `resources`.

```sh
kubectl apply -f - << EOF
apiVersion: core.k8sgpt.ai/v1alpha1
kind: K8sGPT
metadata:
  name: k8sgpt-sample
  namespace: k8sgpt-operator-system
spec:
  ai:
    enabled: true
    model: gpt-4o-mini
    backend: openai
    secret:
      name: k8sgpt-sample-secret
      key: openai-api-key
  noCache: false
  repository: ghcr.io/k8sgpt-ai/k8sgpt
  resources:
    limits:
      cpu: 10
      memory: 512Mi
    requests:
      cpu: 200m
      memory: 156Mi
EOF
```

</details>

<details>
<summary>IAM roles for service accounts (IRSA)</summary>
For users of IRSA, it is possible to configure the K8sGPT Custom Resource to point to the current ARN for your in cluster Service Account.

See example below
```
apiVersion: core.k8sgpt.ai/v1alpha1
kind: K8sGPT
metadata:
  name: k8sgpt-sample
  namespace: k8sgpt-operator-system
spec:
  extraOptions:
    serviceAccountIRSA: <arn>
...
```

</details>

<details>
<summary>sink (integrations) </summary>

Optional parameters available for sink.  
('type', 'webhook' are required parameters.)

| tool        | channel | icon_url | username |
| ----------- | ------- | -------- | -------- |
| Slack       |         |          |          |
| Mattermost  | ✔️      | ✔️       | ✔️       |
| CloudEvents |         |          |          |

</details>

<details>
<summary>Filters (Analyzers)</summary>

The `filters` field allows you to specify which analyzers K8sGPT should use when scanning your cluster. By default, K8sGPT enables a set of core analyzers. You can use filters to enable additional optional analyzers or to restrict analysis to specific resource types.

**Core Analyzers** (enabled by default):
- Pod
- Deployment
- ReplicaSet
- PersistentVolumeClaim
- Service
- Ingress
- StatefulSet
- Job
- CronJob
- Node
- ValidatingWebhookConfiguration
- MutatingWebhookConfiguration
- ConfigMap

**Optional Analyzers** (disabled by default):
- HorizontalPodAutoscaler
- PodDisruptionBudget
- NetworkPolicy
- Log
- GatewayClass
- Gateway
- HTTPRoute

**Important**: When you specify the `filters` field, it replaces the default analyzer list. To enable optional analyzers while keeping the defaults, you must explicitly list all the analyzers you want to use.

Example - Enable Log and HPA analyzers along with some core analyzers:

```sh
kubectl apply -f - << EOF
apiVersion: core.k8sgpt.ai/v1alpha1
kind: K8sGPT
metadata:
  name: k8sgpt-sample
  namespace: k8sgpt-operator-system
spec:
  ai:
    enabled: true
    model: gpt-4o-mini
    backend: openai
    secret:
      name: k8sgpt-sample-secret
      key: openai-api-key
  noCache: false
  repository: ghcr.io/k8sgpt-ai/k8sgpt
  version: v0.4.32
  filters:
    - Pod
    - Deployment
    - Service
    - ReplicaSet
    - Ingress
    - StatefulSet
    - Job
    - CronJob
    - Node
    - Log
    - HorizontalPodAutoscaler
EOF
```

Example - Analyze only Pods and Deployments:

```sh
kubectl apply -f - << EOF
apiVersion: core.k8sgpt.ai/v1alpha1
kind: K8sGPT
metadata:
  name: k8sgpt-sample
  namespace: k8sgpt-operator-system
spec:
  ai:
    enabled: true
    model: gpt-4o-mini
    backend: openai
    secret:
      name: k8sgpt-sample-secret
      key: openai-api-key
  noCache: false
  repository: ghcr.io/k8sgpt-ai/k8sgpt
  version: v0.4.32
  filters:
    - Pod
    - Deployment
EOF
```

</details>

## Helm values

For details please see [here](chart/operator/values.yaml)

## License

[![FOSSA Status](https://app.fossa.com/api/projects/git%2Bgithub.com%2Fk8sgpt-ai%2Fk8sgpt-operator.svg?type=large)](https://app.fossa.com/projects/git%2Bgithub.com%2Fk8sgpt-ai%2Fk8sgpt-operator?ref=badge_large)
