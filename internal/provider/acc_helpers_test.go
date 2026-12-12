// Copyright (c) Xianpeng Shen
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/shenxianpeng/terraform-provider-bitbucketdc/internal/client"
)

// accEnv holds the names of the objects bootstrap.js created.
type accEnv struct{ project, repo, group, user string }

func testAccEnv() accEnv {
	return accEnv{
		project: os.Getenv("BITBUCKET_DC_TEST_PROJECT"),
		repo:    os.Getenv("BITBUCKET_DC_TEST_REPO"),
		group:   os.Getenv("BITBUCKET_DC_TEST_GROUP"),
		user:    os.Getenv("BITBUCKET_DC_TEST_USER"),
	}
}

func testAccClient(t *testing.T) *client.Client {
	t.Helper()
	c, err := client.New(os.Getenv(envServerURL), os.Getenv(envToken), "acceptance-test")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// testAccProjectAccessKey adds a fresh SSH access key to the project and returns its ID.
func testAccProjectAccessKey(t *testing.T, project string) int64 {
	t.Helper()
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	var blob bytes.Buffer
	for _, part := range [][]byte{[]byte("ssh-ed25519"), pub} {
		_ = binary.Write(&blob, binary.BigEndian, uint32(len(part)))
		blob.Write(part)
	}
	body, _ := json.Marshal(map[string]any{
		"key":        map[string]string{"text": "ssh-ed25519 " + base64.StdEncoding.EncodeToString(blob.Bytes()), "label": "acceptance"},
		"permission": "PROJECT_READ",
	})
	url := strings.TrimRight(os.Getenv(envServerURL), "/") + "/rest/keys/1.0/projects/" + project + "/ssh"
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+os.Getenv(envToken))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out struct {
		Key struct {
			ID int64 `json:"id"`
		} `json:"key"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil || resp.StatusCode != http.StatusCreated || out.Key.ID == 0 {
		t.Fatalf("create access key: status %d, err %v", resp.StatusCode, err)
	}
	return out.Key.ID
}

// testAccCheckGone runs check for every resource of resourceType left in state
// after destroy; check returns an error if the object still exists.
func testAccCheckGone(t *testing.T, resourceType string, check func(c *client.Client, attrs map[string]string) error) func(*terraform.State) error {
	return func(s *terraform.State) error {
		c := testAccClient(t)
		for _, rs := range s.RootModule().Resources {
			if rs.Type != resourceType {
				continue
			}
			if err := check(c, rs.Primary.Attributes); err != nil {
				return fmt.Errorf("%s %s: %w", resourceType, rs.Primary.ID, err)
			}
		}
		return nil
	}
}

func scopeFromAttrs(a map[string]string) client.Scope {
	return client.Scope{ProjectKey: a["project_key"], RepositorySlug: a["repository_slug"]}
}
