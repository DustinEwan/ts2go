package tsgo

import "testing"

func TestProcessGlobalMembers(t *testing.T) {
	env := Get(Process, Key("env"))
	if env.Kind() != KindObject {
		t.Fatalf("process.env kind = %v, want object", env.Kind())
	}
	plat := Get(Process, Key("platform"))
	if plat.Kind() != KindString {
		t.Fatalf("process.platform kind = %v, want string", plat.Kind())
	}
	if plat.GoString() == "" {
		t.Fatalf("process.platform is empty")
	}
	pid := Get(Process, Key("pid"))
	if pid.Kind() != KindNumber {
		t.Fatalf("process.pid kind = %v, want number", pid.Kind())
	}
	if Num(pid) <= 0 {
		t.Fatalf("process.pid = %v, want positive", Num(pid))
	}
	argv := Get(Process, Key("argv"))
	if argv.Kind() != KindArray {
		t.Fatalf("process.argv kind = %v, want array", argv.Kind())
	}
	cwd := Get(Process, Key("cwd"))
	if Call(cwd).Kind() != KindString {
		t.Fatalf("process.cwd() kind = %v, want string", Call(cwd).Kind())
	}
	execPath := Get(Process, Key("execPath"))
	if execPath.Kind() != KindString {
		t.Fatalf("process.execPath kind = %v, want string", execPath.Kind())
	}
}
