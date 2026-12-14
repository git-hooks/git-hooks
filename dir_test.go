package main

import (
	"encoding/json"
	"io/ioutil"
	"os"
	"os/user"
	"path/filepath"
	"reflect"
	"testing"
)

func TestListHooksInDirExcludes(t *testing.T) {
	dir, err := ioutil.TempDir("", "git-hooks-excludes")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	all := []string{"a", "b", "b-extra", "c", "d"}
	for _, trigger := range []string{"pre-commit", "commit-msg"} {
		target := filepath.Join(dir, trigger)
		if err := os.Mkdir(target, 0755); err != nil {
			t.Fatal(err)
		}
		for _, name := range all {
			if err := ioutil.WriteFile(filepath.Join(target, name), nil, 0755); err != nil {
				t.Fatal(err)
			}
		}
	}

	repoID, _ := gitExec(GIT["FirstCommit"])
	username := ""
	if account, err := user.Current(); err == nil {
		username = account.Username
	}
	repoRules := map[string]interface{}{
		"pre-commit": []string{"b", "c", "b", "b-*", "missing"},
		"commit-msg": "*",
	}
	scopedRules := map[string]interface{}{repoID: repoRules}
	adjacentRules := map[string]interface{}{repoID: map[string]interface{}{
		"pre-commit": []string{"b", "b-extra"},
		"commit-msg": "*",
	}}
	excluded := map[string][]string{"pre-commit": {"a", "b-extra", "d"}}
	unfiltered := map[string][]string{"pre-commit": all, "commit-msg": all}
	for _, tc := range []struct {
		name, scope string
		rules       map[string]interface{}
		want        map[string][]string
	}{
		{"adjacent names", "user", adjacentRules, map[string][]string{"pre-commit": {"a", "c", "d"}}},
		{"user", "user", scopedRules, excluded},
		{"global", "global", map[string]interface{}{username: scopedRules}, excluded},
		{"project", "project", scopedRules, unfiltered},
		{"another repo", "user", map[string]interface{}{repoID + "-other": repoRules}, unfiltered},
		{"wildcard precedence", "global", map[string]interface{}{
			"*": map[string]interface{}{
				"*":    repoRules,
				repoID: map[string]interface{}{"pre-commit": "*"},
			},
			username: map[string]interface{}{repoID: map[string]interface{}{"pre-commit": "*"}},
		}, excluded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := json.Marshal(tc.rules)
			if err != nil {
				t.Fatal(err)
			}
			if err := ioutil.WriteFile(filepath.Join(dir, "excludes.json"), data, 0644); err != nil {
				t.Fatal(err)
			}
			got, err := listHooksInDir(tc.scope, dir)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("listHooksInDir() = %#v, want %#v", got, tc.want)
			}
		})
	}
}
