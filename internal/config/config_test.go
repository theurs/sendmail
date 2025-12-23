package config

import (
 "reflect"
 "testing"
)

func TestParseFlags(t *testing.T) {
 tests := []struct {
  name     string
  args     []string
  expected Config
  hasError bool
 }{
  {
   name: "set token",
   args: []string{"cmd", "-set-token", "test_token"},
   expected: Config{
    SetToken: "test_token",
   },
   hasError: false,
  },
  {
   name: "set target",
   args: []string{"cmd", "-set-target", "123456"},
   expected: Config{
    SetTarget: "123456",
   },
   hasError: false,
  },
  {
   name: "files only",
   args: []string{"cmd", "-f", "file1.txt", "-f", "file2.txt"},
   expected: Config{
    Files: []string{"file1.txt", "file2.txt"},
   },
   hasError: false,
  },
  {
   name: "mixed args",
   args: []string{"cmd", "-f", "file1.txt", "-i", "image.jpg", "-a", "audio.mp3", "-v", "video.mp4"},
   expected: Config{
    Files:  []string{"file1.txt"},
    Images: []string{"image.jpg"},
    Audios: []string{"audio.mp3"},
    Videos: []string{"video.mp4"},
   },
   hasError: false,
  },
  {
   name:     "no args",
   args:     []string{"cmd"},
   expected: Config{},
   hasError: false,
  },
 }

 for _, tt := range tests {
  t.Run(tt.name, func(t *testing.T) {
   result, err := ParseFlags(tt.args)
   
   if (err != nil) != tt.hasError {
    t.Errorf("ParseFlags() error = %v, wantErr %v", err, tt.hasError)
    return
   }
   
   if !reflect.DeepEqual(result, tt.expected) {
    t.Errorf("ParseFlags() = %v, want %v", result, tt.expected)
   }
  })
 }
}

func TestConfigValidate(t *testing.T) {
 tests := []struct {
  name     string
  config   Config
  hasError bool
 }{
  {
   name: "valid - only token",
   config: Config{
    SetToken: "token",
   },
   hasError: false,
  },
  {
   name: "valid - only target",
   config: Config{
    SetTarget: "target",
   },
   hasError: false,
  },
  {
   name: "invalid - both token and target",
   config: Config{
    SetToken:  "token",
    SetTarget: "target",
   },
   hasError: true,
  },
  {
   name: "valid - no special flags",
   config: Config{
    Files: []string{"file.txt"},
   },
   hasError: false,
  },
 }

 for _, tt := range tests {
  t.Run(tt.name, func(t *testing.T) {
   err := tt.config.Validate()
   
   if (err != nil) != tt.hasError {
    t.Errorf("Config.Validate() error = %v, wantErr %v", err, tt.hasError)
   }
  })
 }
}