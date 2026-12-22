package admin

import "testing"

func TestCreateCommandRequiresEmailAndPassword(t *testing.T) {
	for _, name := range []string{"email", "password"} {
		f := createCmd.Flags().Lookup(name)
		if f == nil {
			t.Fatalf("--%s flag missing", name)
		}
		if f.Annotations["cobra_annotation_bash_completion_one_required_flag"] == nil {
			t.Fatalf("--%s should be required", name)
		}
	}
	if c, _, err := AdminCmd.Find([]string{"create"}); err != nil || c != createCmd {
		t.Fatal("admin create is not registered")
	}
}
