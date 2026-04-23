package main

import (
	"testing"
)

func TestConvertWindowsToWSLPath(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"drive C backslash", `C:\Users\dev\project`, "/mnt/c/Users/dev/project"},
		{"drive D backslash", `D:\data\files`, "/mnt/d/data/files"},
		{"drive lowercase", `c:\temp`, "/mnt/c/temp"},
		{"forward slashes", "C:/Users/dev/project", "/mnt/c/Users/dev/project"},
		{"mixed slashes", `C:\Users/dev\project`, "/mnt/c/Users/dev/project"},
		{"root of drive", `C:\`, "/mnt/c/"},
		{"linux path unchanged", "/home/user/data", "/home/user/data"},
		{"relative path unchanged", "./out", "./out"},
		{"named volume unchanged", "myvolume", "myvolume"},
		{"empty string", "", ""},
		{"short string", "C", "C"},
		{"drive letter only", "C:", "C:"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := convertWindowsToWSLPath(tt.input)
			if got != tt.expected {
				t.Errorf("convertWindowsToWSLPath(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestConvertVolumeArg(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			"windows host path with container path",
			`C:\Users\dev\reports:/data/out`,
			"/mnt/c/Users/dev/reports:/data/out",
		},
		{
			"windows host path with container path and options",
			`C:\Users\dev\reports:/data/out:ro`,
			"/mnt/c/Users/dev/reports:/data/out:ro",
		},
		{
			"windows forward slashes",
			"C:/Users/dev/reports:/data/out",
			"/mnt/c/Users/dev/reports:/data/out",
		},
		{
			"windows host path only",
			`C:\Users\dev\reports`,
			"/mnt/c/Users/dev/reports",
		},
		{
			"named volume with container path",
			"myvolume:/data",
			"myvolume:/data",
		},
		{
			"named volume with options",
			"myvolume:/data:ro",
			"myvolume:/data:ro",
		},
		{
			"linux path unchanged",
			"/home/user:/data",
			"/home/user:/data",
		},
		{
			"anonymous volume",
			"/data",
			"/data",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := convertVolumeArg(tt.input)
			if got != tt.expected {
				t.Errorf("convertVolumeArg(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestConvertMountArg(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			"bind mount with source",
			`type=bind,source=C:\Users\dev\reports,target=/data/out`,
			"type=bind,source=/mnt/c/Users/dev/reports,target=/data/out",
		},
		{
			"bind mount with src shorthand",
			`type=bind,src=C:\Users\dev\reports,target=/data/out`,
			"type=bind,src=/mnt/c/Users/dev/reports,target=/data/out",
		},
		{
			"bind mount with options",
			`type=bind,source=C:\path,target=/data,readonly`,
			"type=bind,source=/mnt/c/path,target=/data,readonly",
		},
		{
			"linux source unchanged",
			"type=bind,source=/home/user,target=/data",
			"type=bind,source=/home/user,target=/data",
		},
		{
			"named volume mount",
			"type=volume,source=myvolume,target=/data",
			"type=volume,source=myvolume,target=/data",
		},
		{
			"forward slash windows path",
			"type=bind,source=C:/Users/dev,target=/data",
			"type=bind,source=/mnt/c/Users/dev,target=/data",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := convertMountArg(tt.input)
			if got != tt.expected {
				t.Errorf("convertMountArg(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestConvertArgs(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected []string
	}{
		{
			"volume flag with space",
			[]string{"run", "-v", `C:\Users\dev:/data`, "image"},
			[]string{"run", "-v", "/mnt/c/Users/dev:/data", "image"},
		},
		{
			"volume flag with equals",
			[]string{"run", `-v=C:\Users\dev:/data`, "image"},
			[]string{"run", "-v=/mnt/c/Users/dev:/data", "image"},
		},
		{
			"long volume flag with space",
			[]string{"run", "--volume", `C:\Users\dev:/data`, "image"},
			[]string{"run", "--volume", "/mnt/c/Users/dev:/data", "image"},
		},
		{
			"long volume flag with equals",
			[]string{"run", `--volume=C:\Users\dev:/data`, "image"},
			[]string{"run", "--volume=/mnt/c/Users/dev:/data", "image"},
		},
		{
			"mount flag with space",
			[]string{"run", "--mount", `type=bind,source=C:\Users\dev,target=/data`, "image"},
			[]string{"run", "--mount", "type=bind,source=/mnt/c/Users/dev,target=/data", "image"},
		},
		{
			"mount flag with equals",
			[]string{"run", `--mount=type=bind,source=C:\Users\dev,target=/data`, "image"},
			[]string{"run", "--mount=type=bind,source=/mnt/c/Users/dev,target=/data", "image"},
		},
		{
			"multiple volume flags",
			[]string{"run", "-v", `C:\path1:/data1`, "-v", `C:\path2:/data2:ro`, "image"},
			[]string{"run", "-v", "/mnt/c/path1:/data1", "-v", "/mnt/c/path2:/data2:ro", "image"},
		},
		{
			"mixed volume and mount",
			[]string{"run", "-v", `C:\path:/data`, "--mount", `type=bind,source=D:\src,target=/src`, "image"},
			[]string{"run", "-v", "/mnt/c/path:/data", "--mount", "type=bind,source=/mnt/d/src,target=/src", "image"},
		},
		{
			"non-volume args unchanged",
			[]string{"run", "--name", "mycontainer", "-e", "FOO=bar", "image"},
			[]string{"run", "--name", "mycontainer", "-e", "FOO=bar", "image"},
		},
		{
			"named volume unchanged",
			[]string{"run", "-v", "myvolume:/data", "image"},
			[]string{"run", "-v", "myvolume:/data", "image"},
		},
		{
			"linux paths unchanged",
			[]string{"run", "-v", "/home/user:/data", "image"},
			[]string{"run", "-v", "/home/user:/data", "image"},
		},
		{
			"no args",
			[]string{},
			[]string{},
		},
		{
			"volume flag at end without value",
			[]string{"run", "-v"},
			[]string{"run", "-v"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := convertArgs(tt.input)
			if len(got) != len(tt.expected) {
				t.Fatalf("convertArgs(%v) returned %d args, want %d\n  got:  %v\n  want: %v",
					tt.input, len(got), len(tt.expected), got, tt.expected)
			}
			for i := range got {
				if got[i] != tt.expected[i] {
					t.Errorf("convertArgs(%v)[%d] = %q, want %q", tt.input, i, got[i], tt.expected[i])
				}
			}
		})
	}
}
