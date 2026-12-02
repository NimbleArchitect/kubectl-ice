package plugin

import (
	"fmt"
	"testing"

	v1 "k8s.io/api/core/v1"
)

// *****************
// securityBuildRow
// *****************
var securityPodRunAsGroup int64 = 1000

type securityRunAsGroupTest struct {
	name           string
	podContext     *v1.PodSecurityContext
	containerGroup int64
}

var securityRunAsGroupTests = []securityRunAsGroupTest{
	{"nil pod security context", nil, 2000},
	{"empty pod security context", &v1.PodSecurityContext{}, 2000},
	{"container overrides pod", &v1.PodSecurityContext{RunAsGroup: &securityPodRunAsGroup}, 2000},
}

func TestSecurityContainerRunAsGroup(t *testing.T) {
	for _, test := range securityRunAsGroupTests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			containerGroup := test.containerGroup
			pod := v1.Pod{
				Spec: v1.PodSpec{
					Containers: []v1.Container{
						{
							Name: "web",
							SecurityContext: &v1.SecurityContext{
								RunAsGroup: &containerGroup,
							},
						},
					},
				},
			}
			if test.podContext != nil {
				pod.Spec.SecurityContext = test.podContext
			}

			s := security{}
			info := BuilderInformation{Data: ParentData{pod: pod}}
			rows, err := s.BuildContainerSpec(pod.Spec.Containers[0], info)
			if err != nil {
				t.Errorf("Output error %v not equal to expected nil", err)
				return
			}
			if len(rows) != 1 || len(rows[0]) != 6 {
				t.Errorf("Output %#v not equal to expected a single row of 6 cells", rows)
				return
			}

			got := rows[0][5]
			expected := fmt.Sprintf("%d", test.containerGroup)
			if got.text != expected || got.number != test.containerGroup {
				t.Errorf("Output %q (%d) not equal to expected %q (%d)", got.text, got.number, expected, test.containerGroup)
			}
		})
	}
}

// *****************
// seLinuxBuildRow
// *****************
type securitySELinuxTest struct {
	name       string
	podContext *v1.PodSecurityContext
	user       string
}

var securitySELinuxTests = []securitySELinuxTest{
	{"nil pod security context", nil, "system_u"},
	{"empty pod security context", &v1.PodSecurityContext{}, "system_u"},
	{"container overrides pod", &v1.PodSecurityContext{SELinuxOptions: &v1.SELinuxOptions{User: "pod_u"}}, "container_u"},
}

func TestSecurityContainerSELinux(t *testing.T) {
	for _, test := range securitySELinuxTests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			pod := v1.Pod{
				Spec: v1.PodSpec{
					Containers: []v1.Container{
						{
							Name: "web",
							SecurityContext: &v1.SecurityContext{
								SELinuxOptions: &v1.SELinuxOptions{
									User: test.user,
								},
							},
						},
					},
				},
			}
			if test.podContext != nil {
				pod.Spec.SecurityContext = test.podContext
			}

			s := security{ShowSELinuxOptions: true}
			info := BuilderInformation{Data: ParentData{pod: pod}}
			rows, err := s.BuildContainerSpec(pod.Spec.Containers[0], info)
			if err != nil {
				t.Errorf("Output error %v not equal to expected nil", err)
				return
			}
			if len(rows) != 1 || len(rows[0]) != 4 {
				t.Errorf("Output %#v not equal to expected a single row of 4 cells", rows)
				return
			}

			got := rows[0][0]
			if got.text != test.user {
				t.Errorf("Output %q not equal to expected %q", got.text, test.user)
			}
		})
	}
}
