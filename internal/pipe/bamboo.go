package pipe

import (
	"bytes"
	"strings"

	"gopkg.in/yaml.v3"
)

func sc(v string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v} }
func bl(v bool) *yaml.Node {
	val := "false"
	if v {
		val = "true"
	}
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: val}
}
func in(v string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: v} }
func mp(kv ...*yaml.Node) *yaml.Node {
	return &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Content: kv}
}
func sq(items ...*yaml.Node) *yaml.Node {
	return &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq", Content: items}
}
func lit(v string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v, Style: yaml.LiteralStyle}
}

func bambooJob(key string, scripts string, junit string, artifacts []string, name, req string) *yaml.Node {
	tasks := sq(
		mp(sc("checkout"), mp(sc("force-clean-build"), bl(true))),
		mp(sc("script"), mp(sc("interpreter"), sc("BINSH_OR_CMDEXE"), sc("scripts"), sq(lit(scripts)))),
		mp(sc("junit"), mp(sc("results"), sc(junit))),
	)
	kv := []*yaml.Node{sc("key"), sc(key), sc("tasks"), tasks}
	if len(artifacts) > 0 {
		var arts []*yaml.Node
		for n, p := range artifacts {
			arts = append(arts, mp(sc("name"), sc(name+"-"+string(rune('a'+n))), sc("pattern"), sc(p), sc("shared"), bl(true), sc("required"), bl(false)))
		}
		kv = append(kv, sc("artifacts"), sq(arts...))
	}
	kv = append(kv, sc("requirements"), sq(sc(req)))
	return mp(kv...)
}

// BambooSpec renders a Bamboo YAML spec. Secrets are plan variables named in the scripts; the spec holds no values.
func BambooSpec(s *Spec) (string, error) {
	var jobs []*yaml.Node
	var jobDefs [][2]*yaml.Node
	if a := s.Android; a != nil {
		jobs = append(jobs, sc("Android"))
		script := androidBuild(s)
		if a.Keystore != "" {
			script += "echo \"$bamboo_KEYSTORE_B64\" | base64 -d > keystore.jks\nKEYSTORE_FILE=\"$PWD/keystore.jks\"\n"
		}
		script += androidGradle(s, bambooNames) + publish(s, bambooNames, a.Artifacts)
		jobDefs = append(jobDefs, [2]*yaml.Node{sc("Android"), bambooJob("AND", strings.ReplaceAll(script, "$BUILD_ID", "${bamboo.buildNumber}"), "**/build/test-results/**/*.xml", a.Artifacts, "android", a.Agent)})
	}
	if i := s.IOS; i != nil {
		jobs = append(jobs, sc("iOS"))
		script := ""
		if i.Certificate != "" && i.Profile != "" {
			script += "echo \"$bamboo_CERT_P12_B64\" | base64 -d > cert.p12\nCERT_P12=\"$PWD/cert.p12\"\necho \"$bamboo_PROFILE_B64\" | base64 -d > ci.mobileprovision\nPROFILE_FILE=\"$PWD/ci.mobileprovision\"\n"
		}
		script += iosBuild(s, bambooNames) + publish(s, bambooNames, i.Artifacts)
		jobDefs = append(jobDefs, [2]*yaml.Node{sc("iOS"), bambooJob("IOS", strings.ReplaceAll(script, "$BUILD_ID", "${bamboo.buildNumber}"), "build/reports/junit/*.xml", i.Artifacts, "ios", i.Agent)})
	}
	stages := []*yaml.Node{mp(sc("Build"), mp(sc("jobs"), sq(jobs...)))}
	if d := s.Deploy; d != nil {
		var dl []string
		if d.Android != "" {
			dl = append(dl, "bundle exec fastlane android "+d.Android)
		}
		if d.IOS != "" {
			dl = append(dl, "bundle exec fastlane ios "+d.IOS)
		}
		stages = append(stages, mp(sc("Deploy"), mp(sc("manual"), bl(true), sc("jobs"), sq(sc("Deploy")))))
		jobDefs = append(jobDefs, [2]*yaml.Node{sc("Deploy"), mp(sc("key"), sc("DEP"), sc("tasks"), sq(
			mp(sc("checkout"), mp(sc("force-clean-build"), bl(false))),
			mp(sc("script"), mp(sc("interpreter"), sc("BINSH_OR_CMDEXE"), sc("scripts"), sq(lit("set -euo pipefail\n"+strings.Join(dl, "\n")+"\n")))),
		), sc("requirements"), sq(sc("macos")))})
	}
	root := []*yaml.Node{
		sc("version"), in("2"),
		sc("plan"), mp(sc("project-key"), sc(s.ProjectKey), sc("key"), sc(s.Key), sc("name"), sc(s.Name)),
		sc("stages"), sq(stages...),
	}
	for _, jd := range jobDefs {
		root = append(root, jd[0], jd[1])
	}
	root = append(root,
		sc("triggers"), sq(mp(sc("polling"), mp(sc("period"), in("180")))),
		sc("branches"), mp(sc("create"), sc("for-pull-request"), sc("delete"), mp(sc("after-deleted-days"), in("7"), sc("after-inactive-days"), in("30"))),
	)
	var buf bytes.Buffer
	buf.WriteString("---\n")
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(mp(root...)); err != nil {
		return "", err
	}
	return buf.String(), nil
}
