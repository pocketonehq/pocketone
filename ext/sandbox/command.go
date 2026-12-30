package sandbox

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/spf13/cobra"
	"pocketone.dev/ext/extkit/js"
)

// PocketBase's docs add console commands as a hook file loads: $app.rootCmd.addCommand(new Command({ use, run })). A
// sandboxed app has no command line of its own, and the process's is the host's, so JS never gets a Go command: the
// Command class and $app.rootCmd are plain JS stand-ins that take a command's description and do nothing with it, and
// Go's own command types are hidden (hiddenPackages).

// commandNoops are cobra.Command's methods that describe a command. On the stand-in they return undefined.
var commandNoops = []string{
	"AddCommand", "RemoveCommand", "ResetCommands", "AddGroup", "ResetFlags",
	"MarkFlagRequired", "MarkPersistentFlagRequired", "MarkFlagFilename", "MarkPersistentFlagFilename", "MarkFlagDirname",
	"MarkPersistentFlagDirname", "MarkFlagCustom", "MarkFlagsRequiredTogether", "MarkFlagsOneRequired",
	"MarkFlagsMutuallyExclusive", "RegisterFlagCompletionFunc",
	"SetArgs", "SetContext", "SetOut", "SetErr", "SetIn", "SetOutput", "SetUsageFunc", "SetUsageTemplate", "SetHelpFunc",
	"SetHelpTemplate", "SetHelpCommand", "SetHelpCommandGroupID", "SetCompletionCommandGroupID", "SetVersionTemplate",
	"SetFlagErrorFunc", "SetErrPrefix", "SetGlobalNormalizationFunc",
	"InitDefaultHelpCmd", "InitDefaultHelpFlag", "InitDefaultVersionFlag", "InitDefaultCompletionCmd",
}

// commandFlagSets are its methods that return a flag set. The stand-in's has every method, and each does nothing.
var commandFlagSets = []string{"Flags", "PersistentFlags", "LocalFlags", "InheritedFlags", "NonInheritedFlags", "LocalNonPersistentFlags"}

// commandOther are the methods commandClass writes out.
var commandOther = []string{"Commands", "Groups", "Name"}

// commandClass defines the Command global and evaluates to the root command. %s are the JS names of commandNoops and
// commandFlagSets.
const commandClass = `(() => {
	class Command {
		constructor(description) { Object.assign(this, description) }
		commands() { return [] }
		groups() { return [] }
		name() { return String(this.use ?? "").split(" ")[0] }
	}
	const define = (name, value) => Object.defineProperty(Command.prototype, name, { value, writable: true, configurable: true })
	const flags = new Proxy({}, { get: (_, key) => typeof key === "string" ? () => undefined : undefined })
	for (const name of %s) define(name, () => undefined)
	for (const name of %s) define(name, () => flags)
	globalThis.Command = Command
	return new Command()
})()`

func jsNames(names []string) string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = jsName(n)
	}
	b, _ := json.Marshal(out)
	return string(b)
}

// commandApp is $app while hook files load: the app, with the rootCmd field a standalone app (pocketbase.PocketBase)
// has. In a handler $app is the event's app, which has no rootCmd in a standalone app either.
type commandApp struct {
	core.App
	RootCmd any
}

// bindCommands replaces the Command class and gives $app its rootCmd.
func (s *Sandbox) bindCommands(rt js.Runtime) error {
	v, err := rt.Eval(fmt.Sprintf(commandClass, jsNames(commandNoops), jsNames(commandFlagSets)), "<sandbox>")
	if err != nil {
		return err
	}
	app, ok := rt.Get("$app").Export().(core.App)
	if !ok {
		return nil // a runtime without an app
	}
	root := v.Object()
	if err := root.Set("addCommand", js.NativeFunc(func(js.Call) (any, error) {
		s.commandOnce.Do(func() {
			s.log("$app.rootCmd.addCommand: ignored. Commands don't run on a hosted app, which has no command line.")
		})
		return nil, nil
	})); err != nil {
		return err
	}
	return rt.Set("$app", &commandApp{App: app, RootCmd: root})
}

// log writes a line to the app's own log.
func (s *Sandbox) log(message string) {
	if s.Console != nil {
		s.Console("stdout", message)
		return
	}
	fmt.Fprintln(os.Stdout, message)
}

// missingCommandMethods are cobra.Command's methods the stand-in doesn't have, for the app's types.
func missingCommandMethods() []string {
	have := map[string]bool{}
	for _, names := range [][]string{commandNoops, commandFlagSets, commandOther} {
		for _, n := range names {
			have[n] = true
		}
	}
	var out []string
	for t, i := reflect.TypeOf(&cobra.Command{}), 0; i < t.NumMethod(); i++ {
		if n := t.Method(i).Name; !have[n] {
			out = append(out, n)
		}
	}
	return out
}
