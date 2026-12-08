package screen

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mhbidhan/lazycurl/collectionio"
	"github.com/mhbidhan/lazycurl/store"
)

func parseFileCommand(line string) (name, arg string, ok bool) {
	line = strings.TrimSpace(line)
	if line == "" {
		return "", "", false
	}
	parts := strings.SplitN(line, " ", 2)
	name = parts[0]
	if len(parts) == 2 {
		arg = strings.TrimSpace(parts[1])
	}
	return name, arg, true
}

func runImportCommand(st store.Store, line string) tea.Cmd {
	name, path, ok := parseFileCommand(line)
	if !ok || name != "import" {
		return nil
	}
	if path == "" {
		return func() tea.Msg { return commandStatusMsg{Text: "Import failed: path is required"} }
	}
	data, err := collectionio.ReadFile(path)
	if err != nil {
		return func() tea.Msg { return commandStatusMsg{Text: "Import failed: " + err.Error()} }
	}
	res, err := collectionio.Decode(path, data)
	if err != nil {
		return func() tea.Msg { return commandStatusMsg{Text: "Import failed: " + err.Error()} }
	}
	in := store.CollectionImport{Name: res.Collection.Name}
	in.Environments = make([]store.ImportEnvironment, 0, len(res.Collection.Environments))
	for _, env := range res.Collection.Environments {
		vars := make([]store.EnvironmentVariable, 0, len(env.Variables))
		for _, v := range env.Variables {
			vars = append(vars, store.EnvironmentVariable{Key: v.Key, Value: v.Value})
		}
		in.Environments = append(in.Environments, store.ImportEnvironment{Name: env.Name, Variables: store.MarshalVariables(vars)})
	}
	in.Nodes = convertImportNodes(res.Collection.Nodes)

	coll, summary, err := st.ImportCollection(in)
	if err != nil {
		return func() tea.Msg { return commandStatusMsg{Text: "Import failed: " + err.Error()} }
	}
	msg := fmt.Sprintf("Imported %q — %d folders, %d requests, %d environments", summary.Name, summary.Folders, summary.Requests, summary.Environments)
	if len(res.Warnings) > 0 {
		msg += fmt.Sprintf(" (%d skipped)", len(res.Warnings))
	}
	_ = coll
	return func() tea.Msg { return OpenImportedCollectionMsg{Collection: *coll, Summary: msg} }
}

func convertImportNodes(nodes []collectionio.Node) []store.ImportNode {
	out := make([]store.ImportNode, 0, len(nodes))
	for _, n := range nodes {
		node := store.ImportNode{Name: n.Name}
		switch n.Type {
		case collectionio.NodeDirectory:
			node.Type = store.NodeTypeDirectory
			node.Children = convertImportNodes(n.Children)
		default:
			node.Type = store.NodeTypeRequest
			req := store.NewRequest("")
			if n.Request != nil {
				applyImportedRequest(req, *n.Request)
			}
			node.Request = req
		}
		out = append(out, node)
	}
	return out
}

func applyImportedRequest(req *store.Request, r collectionio.Request) {
	if strings.TrimSpace(r.Method) != "" {
		req.Method = strings.ToUpper(strings.TrimSpace(r.Method))
	} else {
		req.Method = "GET"
	}
	req.URL = r.URL
	req.Headers = store.MarshalKeyValueFields(convertFields(r.Headers))
	req.Query = store.MarshalKeyValueFields(convertFields(r.Query))
	req.BodyType = r.BodyType
	if req.BodyType == "" {
		req.BodyType = "none"
	}
	req.BodyRawType = r.BodyRawType
	if req.BodyRawType == "" {
		req.BodyRawType = "json"
	}
	req.Body = r.Body
	req.BodyFormData = store.MarshalKeyValueFields(convertFields(r.BodyFormData))
	req.BodyURLEncoded = store.MarshalKeyValueFields(convertFields(r.BodyURLEncoded))
	store.NormalizeRequest(req)
}

func convertFields(fields []collectionio.Field) []store.KeyValueField {
	out := make([]store.KeyValueField, 0, len(fields))
	for _, f := range fields {
		t := f.Type
		if t == "" {
			t = "text"
		}
		out = append(out, store.KeyValueField{Key: f.Key, Value: f.Value, Type: t, Enabled: f.Enabled})
	}
	return out
}

func runExportCommand(st store.Store, coll *store.Collection, line string) (string, error) {
	name, path, ok := parseFileCommand(line)
	if !ok || name != "export" {
		return "", fmt.Errorf("unknown command")
	}
	if coll == nil || coll.ID == 0 {
		return "", fmt.Errorf("No collection is open")
	}
	if path == "" {
		return "", fmt.Errorf("path is required")
	}

	nodes, err := st.GetNodes(coll.ID)
	if err != nil {
		return "", err
	}
	envs, err := st.GetEnvironments(coll.ID)
	if err != nil {
		return "", err
	}
	// refresh active env
	activeID := coll.ActiveEnvironmentID
	var active *store.Environment
	for i := range envs {
		if activeID != nil && envs[i].ID == *activeID {
			active = &envs[i]
			break
		}
	}

	export := collectionio.Collection{Name: coll.Name}
	warnings := []string{}
	if len(envs) > 1 {
		warnings = append(warnings, "extra environments omitted")
	}
	// check scripts
	if hasScripts(nodes) {
		warnings = append(warnings, "scripts omitted")
	}
	if active != nil {
		vars, err := store.ParseVariables(active.Variables)
		if err == nil && len(vars) > 0 {
			ev := collectionio.Environment{Name: active.Name}
			for _, v := range vars {
				ev.Variables = append(ev.Variables, collectionio.Variable{Key: v.Key, Value: v.Value})
			}
			export.Environments = []collectionio.Environment{ev}
		}
	}
	export.Nodes = convertExportNodes(buildTree(nodes))

	b, err := collectionio.EncodePostman(export)
	if err != nil {
		return "", err
	}
	if err := collectionio.WriteFileAtomic(path, b); err != nil {
		return "", err
	}

	folders, requests := countNodes(export.Nodes)
	msg := fmt.Sprintf("Exported %q — %d folders, %d requests", coll.Name, folders, requests)
	if len(export.Environments) > 0 {
		msg += ", 1 environment"
	} else {
		msg += ", 0 environments"
	}
	// add warning note if any
	if len(warnings) > 0 {
		msg += " (" + strings.Join(uniqueStrings(warnings), ", ") + ")"
	}
	return msg, nil
}

type nodeTree struct {
	node     store.Node
	children []nodeTree
}

func buildTree(nodes []store.Node) []nodeTree {
	byParent := map[uint][]store.Node{}
	var roots []store.Node
	for _, n := range nodes {
		if n.ParentID == nil {
			roots = append(roots, n)
		} else {
			byParent[*n.ParentID] = append(byParent[*n.ParentID], n)
		}
	}
	var build func(list []store.Node) []nodeTree
	build = func(list []store.Node) []nodeTree {
		out := make([]nodeTree, 0, len(list))
		for _, n := range list {
			out = append(out, nodeTree{node: n, children: build(byParent[n.ID])})
		}
		return out
	}
	return build(roots)
}

func convertExportNodes(nodes []nodeTree) []collectionio.Node {
	out := make([]collectionio.Node, 0, len(nodes))
	for _, n := range nodes {
		cn := collectionio.Node{Name: n.node.Name}
		if n.node.Type == store.NodeTypeDirectory {
			cn.Type = collectionio.NodeDirectory
			cn.Children = convertExportNodes(n.children)
		} else {
			cn.Type = collectionio.NodeRequest
			r := collectionio.Request{Method: "GET", BodyType: "none", BodyRawType: "json"}
			if n.node.Request != nil {
				r.Method = n.node.Request.Method
				r.URL = n.node.Request.URL
				r.Headers = convertStoreFields(n.node.Request.Headers)
				r.Query = convertStoreFields(n.node.Request.Query)
				r.BodyType = n.node.Request.BodyType
				r.BodyRawType = n.node.Request.BodyRawType
				r.Body = n.node.Request.Body
				r.BodyFormData = convertStoreFields(n.node.Request.BodyFormData)
				r.BodyURLEncoded = convertStoreFields(n.node.Request.BodyURLEncoded)
			}
			cn.Request = &r
		}
		out = append(out, cn)
	}
	return out
}

func convertStoreFields(raw string) []collectionio.Field {
	fields, err := store.ParseKeyValueFields(raw)
	if err != nil {
		return nil
	}
	out := make([]collectionio.Field, 0, len(fields))
	for _, f := range fields {
		out = append(out, collectionio.Field{Key: f.Key, Value: f.Value, Type: f.Type, Enabled: f.Enabled})
	}
	return out
}

func hasScripts(nodes []store.Node) bool {
	for _, n := range nodes {
		if n.Request != nil {
			if strings.TrimSpace(n.Request.PreRequestScript) != "" || strings.TrimSpace(n.Request.PostRequestScript) != "" {
				return true
			}
		}
	}
	return false
}

func countNodes(nodes []collectionio.Node) (folders, requests int) {
	for _, n := range nodes {
		if n.Type == collectionio.NodeDirectory {
			folders++
			f, r := countNodes(n.Children)
			folders += f
			requests += r
		} else {
			requests++
		}
	}
	return
}

func uniqueStrings(in []string) []string {
	seen := map[string]struct{}{}
	out := []string{}
	for _, s := range in {
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

// commandStatusMsg reports a command result to the active screen.
type commandStatusMsg struct {
	Text string
}
