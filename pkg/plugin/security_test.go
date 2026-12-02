package plugin

import (
	"testing"

	v1 "k8s.io/api/core/v1"
)

// *****************
// securityBuildRow
// *****************
func TestSecurityContainerRunAsGroupNilPodSecurityContext(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Output panicked (%v) not equal to expected no panic", r)
		}
	}()

	runAsGroup := int64(2000)
	pod := v1.Pod{
		Spec: v1.PodSpec{
			SecurityContext: nil,
			Containers: []v1.Container{
				{
					Name: "web",
					SecurityContext: &v1.SecurityContext{
						RunAsGroup: &runAsGroup,
					},
				},
			},
		},
	}

	s := security{}
	info := BuilderInformation{
		Data: ParentData{pod: pod},
	}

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
	if got.text != "2000" || got.number != runAsGroup {
		t.Errorf("Output %q (%d) not equal to expected \"2000\" (%d)", got.text, got.number, runAsGroup)
	}
}

// *****************
// seLinuxBuildRow
// *****************
func TestSecurityContainerSELinuxNilPodSecurityContext(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Output panicked (%v) not equal to expected no panic", r)
		}
	}()

	pod := v1.Pod{
		Spec: v1.PodSpec{
			SecurityContext: nil,
			Containers: []v1.Container{
				{
					Name: "web",
					SecurityContext: &v1.SecurityContext{
						SELinuxOptions: &v1.SELinuxOptions{
							User: "system_u",
						},
					},
				},
			},
		},
	}

	s := security{ShowSELinuxOptions: true}
	info := BuilderInformation{
		Data: ParentData{pod: pod},
	}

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
	if got.text != "system_u" {
		t.Errorf("Output %q not equal to expected \"system_u\"", got.text)
	}
}
