// MinIO Cloud Storage, (C) 2015, 2016, 2017 MinIO, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package quick stores small JSON/YAML configuration files for the CLI.
package quick

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sync"

	"github.com/fatih/structs"
	"github.com/openstor/openstor-cli/internal/safe"
	yaml "go.yaml.in/yaml/v3"
)

// Config is a file-backed configuration document containing a string Version field.
type Config interface {
	String() string
	Version() string
	Save(string) error
	Load(string) error
	Data() interface{}
	DeepDiff(Config) ([]structs.Field, error)
}

type config struct {
	data interface{}
	lock *sync.RWMutex
}

func (d config) Version() string {
	st := structs.New(d.data)
	f := st.Field("Version")
	return f.Value().(string)
}

func (d config) String() string {
	b, _ := json.MarshalIndent(d.data, "", "\t")
	return string(b)
}

func marshal(filename string, v interface{}) ([]byte, error) {
	if filepath.Ext(filename) == ".yaml" || filepath.Ext(filename) == ".yml" {
		return yaml.Marshal(v)
	}
	return json.MarshalIndent(v, "", "\t")
}

func unmarshal(filename string, data []byte, v interface{}) error {
	if filepath.Ext(filename) == ".yaml" || filepath.Ext(filename) == ".yml" {
		return yaml.Unmarshal(data, v)
	}
	return json.Unmarshal(data, v)
}

func (d config) Save(filename string) error {
	d.lock.Lock()
	defer d.lock.Unlock()
	data, err := marshal(filename, d.data)
	if err != nil {
		return err
	}
	f, err := safe.CreateFile(filename)
	if err != nil {
		return err
	}
	if _, err = f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

func (d config) Load(filename string) error {
	d.lock.Lock()
	defer d.lock.Unlock()
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	return unmarshal(filename, bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")), d.data)
}

func (d config) Data() interface{} { return d.data }

func (d config) DeepDiff(c Config) ([]structs.Field, error) {
	var fields []structs.Field
	for _, currField := range structs.Fields(d.Data()) {
		found := false
		for _, newField := range structs.Fields(c.Data()) {
			if reflect.DeepEqual(currField.Value(), newField.Value()) {
				found = true
				break
			}
		}
		if !found {
			fields = append(fields, *currField)
		}
	}
	return fields, nil
}

func CheckData(data interface{}) error {
	if !structs.IsStruct(data) {
		return fmt.Errorf("interface must be struct type")
	}
	st := structs.New(data)
	f, ok := st.FieldOk("Version")
	if !ok {
		return fmt.Errorf("struct ‘%s’ must have field ‘Version’", st.Name())
	}
	if f.Kind() != reflect.String {
		return fmt.Errorf("‘Version’ field in struct ‘%s’ must be a string type", st.Name())
	}
	return nil
}

// NewConfig creates a file-backed configuration wrapper.
func NewConfig(data interface{}) (Config, error) {
	if err := CheckData(data); err != nil {
		return nil, err
	}
	return &config{data: data, lock: new(sync.RWMutex)}, nil
}

// LoadConfig loads a configuration file into data.
func LoadConfig(filename string, data interface{}) (Config, error) {
	qc, err := NewConfig(data)
	if err != nil {
		return nil, err
	}
	return qc, qc.Load(filename)
}
