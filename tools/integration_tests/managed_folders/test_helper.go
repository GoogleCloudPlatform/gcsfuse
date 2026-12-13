// Copyright 2024 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this FileInNonEmptyManagedFoldersTest  except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package managed_folders

import (
	"context"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"cloud.google.com/go/iam/apiv1/iampb"
	"cloud.google.com/go/storage"
	control "cloud.google.com/go/storage/control/apiv2"
	"github.com/googlecloudplatform/gcsfuse/v3/tools/integration_tests/util/client"
	"github.com/googlecloudplatform/gcsfuse/v3/tools/integration_tests/util/operations"
	"github.com/googlecloudplatform/gcsfuse/v3/tools/integration_tests/util/setup"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	TestDirForManagedFolderTest                           = "TestDirForManagedFolderTest"
	ViewPermission                                        = "objectViewer"
	ManagedFolder1                                        = "managedFolder1"
	ManagedFolder2                                        = "managedFolder2"
	SimulatedFolderNonEmptyManagedFoldersTest             = "simulatedFolderNonEmptyManagedFoldersTes"
	IAMRoleForViewPermission                              = "roles/storage.objectViewer"
	NumberOfObjectsInDirForNonEmptyManagedFoldersListTest = 4
	AdminPermission                                       = "objectAdmin"
	IAMRoleForAdminPermission                             = "roles/storage.objectAdmin"
)

var FileInNonEmptyManagedFoldersTest = "testFileInNonEmptyManagedFoldersTest" + setup.GenerateRandomString(5)

func managedFolderResourceName(bucket, managedFolderPath string) string {
	return fmt.Sprintf("projects/_/buckets/%s/managedFolders/%s", bucket, strings.Trim(managedFolderPath, "/"))
}

func providePermissionToManagedFolder(bucket, managedFolderPath, serviceAccount, iamRole string, t *testing.T) {
	resource := managedFolderResourceName(bucket, managedFolderPath)
	policy, err := testEnv.controlClient.GetIamPolicy(testEnv.ctx, &iampb.GetIamPolicyRequest{
		Resource: resource,
	})
	if err != nil {
		t.Fatalf("Error getting IAM policy for managed folder %s: %v", resource, err)
	}

	policy.Bindings = []*iampb.Binding{
		{
			Role:    iamRole,
			Members: []string{"serviceAccount:" + serviceAccount},
		},
	}

	_, err = testEnv.controlClient.SetIamPolicy(testEnv.ctx, &iampb.SetIamPolicyRequest{
		Resource: resource,
		Policy:   policy,
	})
	if err != nil {
		t.Fatalf("Error in providing permission to managed folder: %v", err)
	}
}

func revokePermissionToManagedFolder(bucket, managedFolderPath, serviceAccount, iamRole string, t *testing.T) {
	resource := managedFolderResourceName(bucket, managedFolderPath)
	policy, err := testEnv.controlClient.GetIamPolicy(testEnv.ctx, &iampb.GetIamPolicyRequest{
		Resource: resource,
	})
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return
		}
		t.Fatalf("Error getting IAM policy for managed folder %s: %v", resource, err)
	}

	member := serviceAccount
	if !strings.HasPrefix(member, "serviceAccount:") {
		member = "serviceAccount:" + member
	}

	var updatedBindings []*iampb.Binding
	modified := false
	for _, b := range policy.Bindings {
		if b.Role != iamRole {
			updatedBindings = append(updatedBindings, b)
			continue
		}
		var remainingMembers []string
		for _, m := range b.Members {
			if m == member {
				modified = true
				continue
			}
			remainingMembers = append(remainingMembers, m)
		}
		if len(remainingMembers) > 0 {
			b.Members = remainingMembers
			updatedBindings = append(updatedBindings, b)
		}
	}
	if !modified {
		return
	}

	policy.Bindings = updatedBindings
	_, err = testEnv.controlClient.SetIamPolicy(testEnv.ctx, &iampb.SetIamPolicyRequest{
		Resource: resource,
		Policy:   policy,
	})
	if err != nil && status.Code(err) != codes.NotFound {
		t.Fatalf("Error in removing permission to managed folder: %v", err)
	}
}

func createDirectoryStructureForNonEmptyManagedFolders(ctx context.Context, storageClient *storage.Client, controlClient *control.StorageControlClient, t *testing.T) bool {
	// testBucket/NonEmptyManagedFoldersTest/managedFolder1
	// testBucket/NonEmptyManagedFoldersTest/managedFolder1/testFile
	// testBucket/NonEmptyManagedFoldersTest/managedFolder2
	// testBucket/NonEmptyManagedFoldersTest/managedFolder2/testFile
	// testBucket/NonEmptyManagedFoldersTest/SimulatedFolderNonEmptyManagedFoldersTest
	// testBucket/NonEmptyManagedFoldersTest/SimulatedFolderNonEmptyManagedFoldersTest/testFile
	// testBucket/NonEmptyManagedFoldersTest/testFile
	bucket, testDir := setup.GetBucketAndObjectBasedOnTypeOfMount(TestDirForManagedFolderTest)
	err := client.DeleteAllObjectsWithPrefix(ctx, storageClient, testDir)
	if err != nil {
		log.Fatalf("Failed to clean up test directory: %v", err)
	}
	f := operations.CreateFile(path.Join("/tmp", FileInNonEmptyManagedFoldersTest), setup.FilePermission_0600, t)
	defer operations.CloseFileShouldNotThrowError(t, f)
	managedFolder1 := path.Join(testDir, ManagedFolder1)
	managedFolder2 := path.Join(testDir, ManagedFolder2)
	simulatedFolderNonEmptyManagedFoldersTest := path.Join(testDir, SimulatedFolderNonEmptyManagedFoldersTest)

	managedFolder1Recreated := client.CreateManagedFoldersInBucket(ctx, controlClient, path.Join(testDir, ManagedFolder1), bucket)
	client.CopyFileInBucket(ctx, storageClient, path.Join("/tmp", FileInNonEmptyManagedFoldersTest), path.Join(managedFolder1, FileInNonEmptyManagedFoldersTest), bucket)
	managedFolder2Recreated := client.CreateManagedFoldersInBucket(ctx, controlClient, path.Join(testDir, ManagedFolder2), bucket)
	client.CopyFileInBucket(ctx, storageClient, path.Join("/tmp", FileInNonEmptyManagedFoldersTest), path.Join(managedFolder2, FileInNonEmptyManagedFoldersTest), bucket)
	client.CopyFileInBucket(ctx, storageClient, path.Join("/tmp", FileInNonEmptyManagedFoldersTest), path.Join(simulatedFolderNonEmptyManagedFoldersTest, FileInNonEmptyManagedFoldersTest), bucket)
	client.CopyFileInBucket(ctx, storageClient, path.Join("/tmp", FileInNonEmptyManagedFoldersTest), path.Join(testDir, FileInNonEmptyManagedFoldersTest), bucket)

	return managedFolder1Recreated || managedFolder2Recreated
}

func cleanup(ctx context.Context, storageClient *storage.Client, controlClient *control.StorageControlClient, bucket, testDir, serviceAccount, iam_role string, t *testing.T) {
	revokePermissionToManagedFolder(bucket, path.Join(testDir, ManagedFolder1), serviceAccount, iam_role, t)
	revokePermissionToManagedFolder(bucket, path.Join(testDir, ManagedFolder2), serviceAccount, iam_role, t)
	client.DeleteManagedFoldersInBucket(ctx, controlClient, path.Join(testDir, ManagedFolder1), setup.TestBucket())
	client.DeleteManagedFoldersInBucket(ctx, controlClient, path.Join(testDir, ManagedFolder2), setup.TestBucket())
	setup.CleanupDirectoryOnGCS(ctx, storageClient, path.Join(bucket, testDir))
}

func listNonEmptyManagedFolders(t *testing.T) {
	// Recursively walk into directory and test.
	err := filepath.WalkDir(path.Join(setup.MntDir(), TestDirForManagedFolderTest), func(path string, dir fs.DirEntry, err error) error {
		if err != nil {
			fmt.Printf("prevent panic by handling failure accessing a path %q: %v\n", path, err)
			return err
		}

		// The object type is not directory.
		if !dir.IsDir() {
			return nil
		}

		objs, err := os.ReadDir(path)
		if err != nil {
			log.Fatal(err)
		}
		// Check if managedFolderTest directory has correct data.
		if dir.Name() == TestDirForManagedFolderTest {
			// numberOfObjects - 4
			if len(objs) != NumberOfObjectsInDirForNonEmptyManagedFoldersListTest {
				t.Errorf("Incorrect number of objects in the directory %s expected %d: got %d: ", dir.Name(), NumberOfObjectsInDirForNonEmptyManagedFoldersListTest, len(objs))
			}

			// testBucket/NonEmptyManagedFoldersTest/managedFolder1  -- ManagedFolder1
			if objs[0].Name() != ManagedFolder1 || !objs[0].IsDir() {
				t.Errorf("Listed incorrect object expected %s: got %s: ", ManagedFolder1, objs[0].Name())
			}

			// testBucket/NonEmptyManagedFoldersTest/managedFolder2     -- ManagedFolder2
			if objs[1].Name() != ManagedFolder2 || !objs[1].IsDir() {
				t.Errorf("Listed incorrect object expected %s: got %s: ", ManagedFolder2, objs[1].Name())
			}

			// testBucket/NonEmptyManagedFoldersTest/SimulatedFolderNonEmptyManagedFoldersTest   -- SimulatedFolderNonEmptyManagedFoldersTest
			if objs[2].Name() != SimulatedFolderNonEmptyManagedFoldersTest || !objs[2].IsDir() {
				t.Errorf("Listed incorrect object expected %s: got %s: ", SimulatedFolderNonEmptyManagedFoldersTest, objs[2].Name())
			}

			// testBucket/NonEmptyManagedFoldersTest/testFile  -- FileInNonEmptyManagedFoldersTest
			if objs[3].Name() != FileInNonEmptyManagedFoldersTest || objs[3].IsDir() {
				t.Errorf("Listed incorrect object expected %s: got %s: ", FileInNonEmptyManagedFoldersTest, objs[3].Name())
			}
			return nil
		}
		// Check if subDirectory is empty.
		if dir.Name() == ManagedFolder1 {
			// numberOfObjects - 1
			if len(objs) != 1 {
				t.Errorf("Incorrect number of objects in the directory %s expected %d: got %d: ", dir.Name(), 1, len(objs))
			}
			// testBucket/NonEmptyManagedFoldersTest/managedFolder1/testFile  -- FileInNonEmptyManagedFoldersTest
			if objs[0].Name() != FileInNonEmptyManagedFoldersTest || objs[0].IsDir() {
				t.Errorf("Listed incorrect object expected %s: got %s: ", FileInNonEmptyManagedFoldersTest, objs[3].Name())
			}
		}
		// Ensure subDirectory is not empty.
		if dir.Name() == ManagedFolder2 {
			// numberOfObjects - 1
			if len(objs) != 1 {
				t.Errorf("Incorrect number of objects in the directory %s expected %d: got %d: ", dir.Name(), 1, len(objs))
			}
			// testBucket/NonEmptyManagedFoldersTest/managedFolder2/testFile  -- FileInNonEmptyManagedFoldersTest
			if objs[0].Name() != FileInNonEmptyManagedFoldersTest || objs[0].IsDir() {
				t.Errorf("Listed incorrect object expected %s: got %s: ", FileInNonEmptyManagedFoldersTest, objs[3].Name())
			}
		}
		// Check if subDirectory is empty.
		if dir.Name() == SimulatedFolderNonEmptyManagedFoldersTest {
			// numberOfObjects - 1
			if len(objs) != 1 {
				t.Errorf("Incorrect number of objects in the directory %s expected %d: got %d: ", dir.Name(), 1, len(objs))
			}

			// testBucket/NonEmptyManagedFoldersTest/SimulatedFolderNonEmptyManagedFoldersTest/testFile  -- FileInNonEmptyManagedFoldersTest
			if objs[0].Name() != FileInNonEmptyManagedFoldersTest || objs[0].IsDir() {
				t.Errorf("Listed incorrect object expected %s: got %s: ", FileInNonEmptyManagedFoldersTest, objs[3].Name())
			}
		}
		return nil
	})
	if err != nil {
		t.Errorf("error walking the path : %v\n", err)
		return
	}
}

func copyDirAndCheckErrForViewPermission(src, dest string, t *testing.T) {
	err := operations.CopyDir(src, dest)
	if err == nil {
		t.Errorf(" Managed folder unexpectedly got copied with view only permission.")
	}

	operations.CheckErrorForReadOnlyFileSystem(t, err)
}

func copyObjectAndCheckErrForViewPermission(src, dest string, t *testing.T) {
	err := operations.CopyObject(src, dest)
	if err == nil {
		t.Errorf("Objects in managed folder unexpectedly got copied with view only permission.")
	}

	operations.CheckErrorForReadOnlyFileSystem(t, err)
}

func moveAndCheckErrForViewPermission(src, dest string, t *testing.T) {
	err := operations.Move(src, dest)
	if err == nil {
		t.Errorf("Objects in managed folder unexpectedly got moved with view only permission.")
	}

	operations.CheckErrorForReadOnlyFileSystem(t, err)
}

func createFileForTest(filePath string, t *testing.T) {
	file, err := os.Create(filePath)
	defer operations.CloseFileShouldNotThrowError(t, file)
	if err != nil {
		t.Errorf("Error in creating local file, %v", err)
	}
}
