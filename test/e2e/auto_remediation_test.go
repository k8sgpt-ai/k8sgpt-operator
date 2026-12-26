//go:build e2e

// Package e2e installs the chart on a Kind cluster and checks auto-remediation
// with a real K8sGPT server, Deployment controller and public registry.
package e2e

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const (
	clusterName   = "k8sgpt-remediation-e2e"
	operatorImage = "k8sgpt-operator:e2e"
	pause         = "registry.k8s.io/pause"
)

type cluster struct {
	*testing.T
	root, kubeconfig string
}

func (c cluster) try(name string, args ...string) (string, error) {
	command := exec.Command(name, args...)
	command.Dir = c.root
	// Never touch the kubeconfig of the person running the test.
	command.Env = append(os.Environ(), "KUBECONFIG="+c.kubeconfig)
	output, err := command.CombinedOutput()
	return strings.TrimSpace(string(output)), err
}

func (c cluster) run(name string, args ...string) string {
	c.Helper()
	output, err := c.try(name, args...)
	if err != nil {
		c.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, output)
	}
	return output
}

func (c cluster) kubectl(args ...string) string {
	c.Helper()
	return c.run("kubectl", args...)
}

func (c cluster) eventually(what string, timeout time.Duration, check func() bool) {
	c.Helper()
	for deadline := time.Now().Add(timeout); time.Now().Before(deadline); time.Sleep(time.Second) {
		if check() {
			return
		}
	}
	mutations, _ := c.try("kubectl", "get", "mutations", "-A", "-o", "yaml")
	logs, _ := c.try("kubectl", "logs", "-n", "k8sgpt", "deploy/op-k8sgpt-operator-controller-manager", "-c", "manager", "--tail=60")
	c.Fatalf("timed out waiting for %s\n%s\n%s", what, mutations, logs)
}

// status returns a status field of the Mutation of a Deployment.
func (c cluster) status(deployment, field string) string {
	value, _ := c.try("kubectl", "get", "mutations", "-n", "k8sgpt", "-o",
		fmt.Sprintf(`jsonpath={.items[?(@.spec.resource.name=="%s")].status.%s}`, deployment, field))
	return value
}

func (c cluster) image(deployment string) string {
	return c.kubectl("get", "deployment", "-n", "shop", deployment, "-o", "jsonpath={.spec.template.spec.containers[0].image}")
}

func (c cluster) deploy(name, image string, command ...string) {
	c.Helper()
	args := []string{"create", "deployment", name, "-n", "shop", "--image=" + image}
	if len(command) > 0 {
		args = append(append(args, "--"), command...)
	}
	c.kubectl(args...)
}

func TestAutoRemediationOnKind(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	c := cluster{T: t, root: filepath.Join(filepath.Dir(file), "..", ".."), kubeconfig: filepath.Join(t.TempDir(), "kubeconfig")}
	testdata := filepath.Join("test", "e2e", "testdata")

	built := make(chan string, 1)
	go func() {
		output, err := c.try("docker", "build", "-t", operatorImage, ".")
		if err == nil {
			output = ""
		}
		built <- output
	}()
	_, _ = c.try("kind", "delete", "cluster", "--name", clusterName)
	t.Cleanup(func() { _, _ = c.try("kind", "delete", "cluster", "--name", clusterName) })
	c.run("kind", "create", "cluster", "--name", clusterName, "--wait", "90s")
	if output := <-built; output != "" {
		t.Fatalf("docker build: %s", output)
	}
	c.run("kind", "load", "docker-image", operatorImage, "--name", clusterName)

	c.kubectl("create", "namespace", "shop")
	c.kubectl("create", "namespace", "k8sgpt")
	c.kubectl("apply", "-n", "k8sgpt", "-f", filepath.Join(testdata, "llm.yaml"), "-f", filepath.Join(testdata, "reviewer.yaml"))
	c.run("helm", "install", "op", "chart/operator", "-n", "k8sgpt", "--wait", "--timeout", "3m",
		"--set", "controllerManager.manager.image.repository=k8sgpt-operator", "--set", "controllerManager.manager.image.tag=e2e")

	if logs := c.kubectl("logs", "-n", "k8sgpt", "deploy/op-k8sgpt-operator-controller-manager", "-c", "manager"); !strings.Contains(logs, "system:serviceaccount:k8sgpt:op-k8sgpt-operator-remediator") {
		t.Error("the operator does not use the remediator identity")
	}

	// "upgrade" has a revision that serves; the others never worked.
	c.deploy("upgrade", pause+":3.9")
	c.kubectl("rollout", "status", "-n", "shop", "deployment/upgrade", "--timeout=90s")
	c.kubectl("set", "image", "-n", "shop", "deployment/upgrade", "pause="+pause+":3.1O")
	c.deploy("typo", pause+":3.1O")
	c.deploy("hopeless", pause+":3.1O", "/does-not-exist")
	c.deploy("crash", pause+":3.10", "/does-not-exist")
	c.kubectl("wait", "-n", "k8sgpt", "pod/llm", "--for=condition=Ready", "--timeout=120s")
	c.kubectl("apply", "-n", "k8sgpt", "-f", filepath.Join(testdata, "k8sgpt.yaml"))

	for deployment, want := range map[string]string{"upgrade": pause + ":3.9", "typo": pause + ":3.10", "hopeless": pause + ":3.10"} {
		c.eventually("a proposal for "+deployment, 4*time.Minute, func() bool { return c.status(deployment, "phase") == "6" })
		if got := c.status(deployment, "proposedImage"); got != want {
			t.Fatalf("%s: proposed %s, want %s", deployment, got, want)
		}
	}
	if got := c.status("upgrade", "proposalSource"); got != "healthy-revision" {
		t.Errorf("upgrade: proposal source = %s", got)
	}
	if got := c.status("crash", "phase"); got != "" {
		t.Errorf("crash: a failure without an image problem has a Mutation in phase %s", got)
	}

	name := c.kubectl("get", "mutations", "-n", "k8sgpt", "-o", `jsonpath={.items[?(@.spec.resource.name=="typo")].metadata.name}`)
	t.Run("only the operator writes Mutations", func(t *testing.T) {
		as := []string{"--as=reviewer", "-n", "k8sgpt"}
		// The reviewer has every permission, so only the policy can refuse.
		refused := func(message string, args ...string) {
			t.Helper()
			output, err := c.try("kubectl", append(args, as...)...)
			if err == nil || !strings.Contains(output, message) {
				t.Errorf("%v: err = %v, output = %s, want %q", args, err, output, message)
			}
		}
		patch := []string{"patch", "mutation", name, "--type=merge", "-p"}
		refused("Only spec.approvedPatchHash", append(patch[:5:5], `{"spec":{"resource":{"name":"upgrade"}}}`)...)
		refused("cannot be changed", append(patch[:5:5], `{"metadata":{"ownerReferences":[{"apiVersion":"v1","kind":"ConfigMap","name":"x","uid":"x"}]}}`)...)
		refused("can change the status", append(patch[:5:5], `{"status":{"proposedImage":"docker.io/evil/backdoor:latest"}}`, "--subresource=status")...)
		forged := filepath.Join(t.TempDir(), "mutation.yaml")
		if err := os.WriteFile(forged, []byte("apiVersion: core.k8sgpt.ai/v1alpha1\nkind: Mutation\nmetadata: {name: forged}\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		refused("can create Mutations", "create", "-f", forged)
	})
	t.Run("identities are narrow", func(t *testing.T) {
		for _, tc := range []struct{ account, verb, resource, want string }{
			{"controller-manager", "patch", "daemonsets", "no"},
			{"controller-manager", "delete", "pods", "no"},
			{"controller-manager", "create", "secrets", "no"},
			{"remediator", "patch", "deployments", "yes"},
			{"remediator", "delete", "deployments", "no"},
			{"remediator", "get", "secrets", "no"},
		} {
			got, _ := c.try("kubectl", "auth", "can-i", tc.verb, tc.resource, "-n", "shop", "--as=system:serviceaccount:k8sgpt:op-k8sgpt-operator-"+tc.account)
			if !strings.HasSuffix(got, tc.want) {
				t.Errorf("%s can %s %s: %s, want %s", tc.account, tc.verb, tc.resource, got, tc.want)
			}
		}
	})

	// Approve exactly one proposal.
	c.kubectl("patch", "mutation", name, "-n", "k8sgpt", "--as=reviewer", "--type=merge", "-p", fmt.Sprintf(`{"spec":{"approvedPatchHash":"%s"}}`, c.status("typo", "patchHash")))
	c.eventually("the approved change to succeed", 2*time.Minute, func() bool { return c.status("typo", "phase") == "3" })
	if got := c.image("typo"); got != pause+":3.10" {
		t.Errorf("typo: image = %s", got)
	}
	if got := c.image("upgrade"); got != pause+":3.1O" {
		t.Errorf("upgrade: changed to %s without approval", got)
	}
	if manager := c.kubectl("get", "deployment", "typo", "-n", "shop", "--show-managed-fields", "-o", "jsonpath={.metadata.managedFields[*].manager}"); !strings.Contains(manager, "k8sgpt-remediator") {
		t.Errorf("field managers = %s", manager)
	}

	c.kubectl("patch", "k8sgpt", "k8sgpt", "-n", "k8sgpt", "--type=merge", "-p", `{"spec":{"ai":{"autoRemediation":{"mode":"Auto"}}}}`)
	c.eventually("the unattended change to succeed", 4*time.Minute, func() bool { return c.status("upgrade", "phase") == "3" })
	c.eventually("the unhealthy change to be rolled back", 4*time.Minute, func() bool { return c.status("hopeless", "phase") == "8" })
	if got := c.image("upgrade"); got != pause+":3.9" {
		t.Errorf("upgrade: image = %s", got)
	}
	if got := c.image("hopeless"); got != pause+":3.1O" {
		t.Errorf("hopeless: image = %s, want the original", got)
	}
}
