// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package clientconfig

// jcode: a provider profile in ~/.jcode/config.toml plus the credential in a
// dotenv file under the XDG config dir. Upstream:
// src/app/api/cli-tools/jcode-settings/route.js.
//
// The profile is named "xrouter" and the env file provider-xrouter.env because
// that is the name jcode itself is invoked with (--provider-profile xrouter);
// renaming it here would document a command that does not exist.

const (
	jcodeProvider = "xrouter"
	jcodeEnvFile  = "provider-xrouter.env"
	jcodeEnvKey   = "JCODE_9ROUTER_API_KEY"
)

type jcodeAdapter struct{ baseAdapter }

func newJcodeAdapter() Adapter {
	return jcodeAdapter{baseAdapter{id: "jcode", paths: jcodePaths}}
}

// jcodeProviderPath is the TOML table the profile lives in.
func jcodeProviderPath() []string { return []string{"providers", jcodeProvider} }

func (a jcodeAdapter) Plan(opts Options) ([]FilePlan, error) {
	paths, err := a.Paths(opts)
	if err != nil {
		return nil, err
	}
	base := jcodeProviderPath()
	edits := []Edit{
		{KeyPath: append(base, "type"), Value: "openai-compatible", CreateIfMissing: true},
		{KeyPath: append(base, "base_url"), Value: withV1(opts.BaseURL), CreateIfMissing: true},
		{KeyPath: append(base, "auth"), Value: "bearer", CreateIfMissing: true},
		// The credential is not in the TOML: jcode reads it from the env file
		// named here, which is why the two writes belong to one adapter.
		{KeyPath: append(base, "api_key_env"), Value: jcodeEnvKey, CreateIfMissing: true},
		{KeyPath: append(base, "env_file"), Value: jcodeEnvFile, CreateIfMissing: true},
		{KeyPath: append(base, "requires_api_key"), ValueJSON: "true", CreateIfMissing: true},
	}
	if opts.Model != "" {
		edits = append(edits, Edit{KeyPath: append(base, "default_model"), Value: opts.Model, CreateIfMissing: true})
	}
	return []FilePlan{
		{File: paths.Files[0], Edits: edits},
		{File: paths.Files[1], Edits: []Edit{
			{KeyPath: []string{jcodeEnvKey}, Value: opts.APIKey, CreateIfMissing: true},
		}},
	}, nil
}

func (a jcodeAdapter) Apply(opts Options) (Result, error) {
	plans, err := a.Plan(opts)
	if err != nil {
		return Result{}, err
	}
	return applyPlans(plans, nil)
}

func (a jcodeAdapter) Reset(opts Options) (Result, error) {
	paths, err := a.Paths(opts)
	if err != nil {
		return Result{}, err
	}
	base := jcodeProviderPath()
	edits := []Edit{
		{KeyPath: append(base, "default_model"), Delete: true},
		{KeyPath: append(base, "requires_api_key"), Delete: true},
		{KeyPath: append(base, "env_file"), Delete: true},
		{KeyPath: append(base, "api_key_env"), Delete: true},
		{KeyPath: append(base, "auth"), Delete: true},
		{KeyPath: append(base, "base_url"), Delete: true},
		{KeyPath: append(base, "type"), Delete: true},
		{KeyPath: base, Delete: true},
	}
	res, err := applyPlans([]FilePlan{
		{File: paths.Files[0], Edits: edits},
		{File: paths.Files[1], Edits: []Edit{{KeyPath: []string{jcodeEnvKey}, Delete: true}}},
	}, nil)
	if err != nil {
		return res, err
	}
	// Both files exist only for this gateway's profile once our keys are gone;
	// a file left empty by the reset is removed, as upstream does.
	for _, f := range paths.Files {
		if !configLeftEmpty(f) {
			continue
		}
		rm, err := removeFileIfExists(f)
		if err != nil {
			return res, err
		}
		res.Changed = res.Changed || rm
	}
	return res, nil
}
