/*
Copyright 2023 K8sGPT Contributors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha1

import (
	"os"
	"path/filepath"
	"reflect"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/yaml"
)

// crdSpecs returns the spec of every CRD in dir, keyed by the name of the CRD.
func crdSpecs(dir string) map[string]any {
	files, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
	Expect(err).NotTo(HaveOccurred())
	Expect(files).NotTo(BeEmpty(), "no CRDs in %s", dir)

	specs := map[string]any{}
	for _, file := range files {
		content, err := os.ReadFile(file)
		Expect(err).NotTo(HaveOccurred())
		crd := unstructured.Unstructured{}
		Expect(yaml.Unmarshal(content, &crd.Object)).To(Succeed(), file)
		specs[crd.GetName()] = crd.Object["spec"]
	}
	return specs
}

var _ = Describe("The CRDs in the Helm chart", func() {
	// The API server drops every field that is missing in the CRD, without an error.
	It("Should have the same spec as the generated CRDs", func() {
		generated := crdSpecs(filepath.Join("..", "..", "config", "crd", "bases"))
		chart := crdSpecs(filepath.Join("..", "..", "chart", "operator", "crds"))

		for name, spec := range generated {
			Expect(chart).To(HaveKey(name), "copy the CRD from config/crd/bases to chart/operator/crds")
			// Not Equal, because it would print both CRDs in full.
			Expect(reflect.DeepEqual(chart[name], spec)).To(BeTrue(),
				"%s differs, copy the changes from config/crd/bases to chart/operator/crds", name)
		}
		Expect(chart).To(HaveLen(len(generated)), "the chart has a CRD that is not in config/crd/bases")
	})
})
