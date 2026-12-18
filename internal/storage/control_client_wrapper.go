// Copyright 2024 Google LLC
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

package storage

import (
	"context"
	"fmt"

	control "cloud.google.com/go/storage/control/apiv2"
	"cloud.google.com/go/storage/control/apiv2/controlpb"
	"github.com/googleapis/gax-go/v2"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/logger"
	"github.com/googlecloudplatform/gcsfuse/v4/internal/storage/storageutil"
	"google.golang.org/grpc/metadata"
)

// userProjectHeader is the request header that names the project to bill and
// to charge quota to.
const userProjectHeader = "x-goog-user-project"

type StorageControlClient interface {
	GetStorageLayout(ctx context.Context,
		req *controlpb.GetStorageLayoutRequest,
		opts ...gax.CallOption) (*controlpb.StorageLayout, error)

	DeleteFolder(ctx context.Context,
		req *controlpb.DeleteFolderRequest,
		opts ...gax.CallOption) error

	GetFolder(ctx context.Context, req *controlpb.GetFolderRequest, opts ...gax.CallOption) (*controlpb.Folder, error)

	RenameFolder(ctx context.Context, req *controlpb.RenameFolderRequest, opts ...gax.CallOption) (*control.RenameFolderOperation, error)

	CreateFolder(ctx context.Context, req *controlpb.CreateFolderRequest, opts ...gax.CallOption) (*controlpb.Folder, error)
}

// storageControlClientWithBillingProject is a wrapper for an existing
// StorageControlClient object in that it passes
// the billing project in every call made through the base StorageControlClient.
type storageControlClientWithBillingProject struct {
	raw            StorageControlClient
	billingProject string
}

func (sccwbp *storageControlClientWithBillingProject) contextWithBillingProject(ctx context.Context) context.Context {
	return metadata.AppendToOutgoingContext(ctx, userProjectHeader, sccwbp.billingProject)
}

func (sccwbp *storageControlClientWithBillingProject) GetStorageLayout(ctx context.Context,
	req *controlpb.GetStorageLayoutRequest,
	opts ...gax.CallOption) (*controlpb.StorageLayout, error) {
	return sccwbp.raw.GetStorageLayout(sccwbp.contextWithBillingProject(ctx), req, opts...)
}

func (sccwbp *storageControlClientWithBillingProject) DeleteFolder(ctx context.Context,
	req *controlpb.DeleteFolderRequest,
	opts ...gax.CallOption) error {
	return sccwbp.raw.DeleteFolder(sccwbp.contextWithBillingProject(ctx), req, opts...)
}

func (sccwbp *storageControlClientWithBillingProject) GetFolder(ctx context.Context, req *controlpb.GetFolderRequest, opts ...gax.CallOption) (*controlpb.Folder, error) {
	return sccwbp.raw.GetFolder(sccwbp.contextWithBillingProject(ctx), req, opts...)
}

func (sccwbp *storageControlClientWithBillingProject) RenameFolder(ctx context.Context, req *controlpb.RenameFolderRequest, opts ...gax.CallOption) (*control.RenameFolderOperation, error) {
	// Don't pass billing-project for LROs as it's not supported.
	return sccwbp.raw.RenameFolder(ctx, req, opts...)
}

func (sccwbp *storageControlClientWithBillingProject) CreateFolder(ctx context.Context, req *controlpb.CreateFolderRequest, opts ...gax.CallOption) (*controlpb.Folder, error) {
	return sccwbp.raw.CreateFolder(sccwbp.contextWithBillingProject(ctx), req, opts...)
}

// storageControlClientWithRetry is a wrapper for an existing StorageControlClient object
// that implements time-bound, exponential backoff retries for Storage Control API calls.
// By default, only GetStorageLayout requests are retried. Retry logic for folder-related
// API calls can be selectively enabled using the WithFolderAPIRetries builder.
// It also provides a WithBillingProject builder to optionally inject billing project headers.
type storageControlClientWithRetry struct {
	raw         StorageControlClient
	retryConfig *storageutil.RetryConfig

	// Whether or not to enable retries for folder APIs.
	enableRetriesOnFolderAPIs bool
	// Whether or not to enable mount retries for GetStorageLayout call.
	enableRetriesOnMount bool
}

func (sccwros *storageControlClientWithRetry) GetStorageLayout(ctx context.Context,
	req *controlpb.GetStorageLayoutRequest,
	opts ...gax.CallOption) (*controlpb.StorageLayout, error) {
	apiCall := func(attemptCtx context.Context) (*controlpb.StorageLayout, error) {
		return sccwros.raw.GetStorageLayout(attemptCtx, req, opts...)
	}

	desc := req.Name
	if req.Prefix != "" {
		desc = fmt.Sprintf("%s (prefix: %q)", req.Name, req.Prefix)
	}

	if sccwros.enableRetriesOnMount {
		return storageutil.ExecuteWithCustomShouldRetryAtLogLevel(ctx, sccwros.retryConfig, "GetStorageLayout", desc, req.RequestId, apiCall, storageutil.ShouldRetryOnMount, logger.LevelInfo)
	}
	return storageutil.ExecuteWithRetryAtLogLevel(ctx, sccwros.retryConfig, "GetStorageLayout", desc, req.RequestId, apiCall, logger.LevelInfo)
}

func (sccwros *storageControlClientWithRetry) DeleteFolder(ctx context.Context,
	req *controlpb.DeleteFolderRequest,
	opts ...gax.CallOption) error {
	if !sccwros.enableRetriesOnFolderAPIs {
		return sccwros.raw.DeleteFolder(ctx, req, opts...)
	}

	apiCall := func(attemptCtx context.Context) (any, error) {
		err := sccwros.raw.DeleteFolder(attemptCtx, req, opts...)
		return struct{}{}, err
	}

	_, err := storageutil.ExecuteWithRetry(ctx, sccwros.retryConfig, "DeleteFolder", req.Name, req.RequestId, apiCall)
	return err
}

func (sccwros *storageControlClientWithRetry) GetFolder(ctx context.Context,
	req *controlpb.GetFolderRequest,
	opts ...gax.CallOption) (*controlpb.Folder, error) {
	if !sccwros.enableRetriesOnFolderAPIs {
		return sccwros.raw.GetFolder(ctx, req, opts...)
	}

	apiCall := func(attemptCtx context.Context) (*controlpb.Folder, error) {
		return sccwros.raw.GetFolder(attemptCtx, req, opts...)
	}

	return storageutil.ExecuteWithRetry(ctx, sccwros.retryConfig, "GetFolder", req.Name, req.RequestId, apiCall)
}

func (sccwros *storageControlClientWithRetry) RenameFolder(ctx context.Context,
	req *controlpb.RenameFolderRequest,
	opts ...gax.CallOption) (*control.RenameFolderOperation, error) {
	// RenameFolder starts a long-running operation, and GCS rejects those when
	// their user project is not the bucket's own project (b/442805436). The auth
	// library adds the quota project of the credentials (for example
	// quota_project_id in application default credentials) as the user project to
	// every call on the channel, and a call cannot remove it.
	//
	// So add an empty value for this call. The request then carries both values.
	// gRPC writes the call metadata after the credential metadata, and GCS uses
	// the last user project it receives, which is the empty one.
	ctx = metadata.AppendToOutgoingContext(ctx, userProjectHeader, "")

	if !sccwros.enableRetriesOnFolderAPIs {
		return sccwros.raw.RenameFolder(ctx, req, opts...)
	}

	apiCall := func(attemptCtx context.Context) (*control.RenameFolderOperation, error) {
		return sccwros.raw.RenameFolder(attemptCtx, req, opts...)
	}

	reqDescription := fmt.Sprintf("%q to %q", req.Name, req.DestinationFolderId)
	return storageutil.ExecuteWithRetry(ctx, sccwros.retryConfig, "RenameFolder", reqDescription, req.RequestId, apiCall)
}

func (sccwros *storageControlClientWithRetry) CreateFolder(ctx context.Context,
	req *controlpb.CreateFolderRequest,
	opts ...gax.CallOption) (*controlpb.Folder, error) {
	if !sccwros.enableRetriesOnFolderAPIs {
		return sccwros.raw.CreateFolder(ctx, req, opts...)
	}

	apiCall := func(attemptCtx context.Context) (*controlpb.Folder, error) {
		return sccwros.raw.CreateFolder(attemptCtx, req, opts...)
	}

	reqDescription := fmt.Sprintf("%q in %q", req.FolderId, req.Parent)
	return storageutil.ExecuteWithRetry(ctx, sccwros.retryConfig, "CreateFolder", reqDescription, req.RequestId, apiCall)
}

// ControlClientOption defines a functional option configuration.
type ControlClientOption func(*clientConfigState)

type clientConfigState struct {
	folderRetries  bool
	billingProject string
}

// WithRetriesOnFolderAPI returns an option that enables folder-level API stall retries.
func WithRetriesOnFolderAPI() ControlClientOption {
	return func(s *clientConfigState) {
		s.folderRetries = true
	}
}

// WithBillingProject returns an option that configures the billing project ID header to be injected into outgoing requests.
func WithBillingProject(project string) ControlClientOption {
	return func(s *clientConfigState) {
		s.billingProject = project
	}
}

// NewStorageControlClient creates a new StorageControlClient wrapping the provided raw client
// with stall retry capabilities and optional billing project header injection.
//
// It automatically unwraps any existing wrapper instances to prevent nested wrapping.
// By default, the wrapper only retries GetStorageLayout requests. Folder API retries
// and billing project headers can be enabled and configured via the provided ControlClientOptions.
func NewStorageControlClient(raw StorageControlClient, clientConfig *storageutil.StorageClientConfig, opts ...ControlClientOption) StorageControlClient {
	var state clientConfigState
	for _, opt := range opts {
		opt(&state)
	}

	// Unwrap raw client to avoid nested wrappers.
	rawClient := raw
	var existingConfig *storageutil.RetryConfig
	// Check if the client is wrapped with billing project header injection first, and peel it off.
	if sccwbp, ok := rawClient.(*storageControlClientWithBillingProject); ok {
		rawClient = sccwbp.raw
	}
	// Check if the client is wrapped with retry logic next, and peel it off while capturing
	// its existing retry configuration.
	if sccwros, ok := rawClient.(*storageControlClientWithRetry); ok {
		rawClient = sccwros.raw
		existingConfig = sccwros.retryConfig
	}

	// 1. Wrap with retry capability
	retryConfig := existingConfig
	if retryConfig == nil && clientConfig != nil {
		retryConfig = storageutil.NewRetryConfig(clientConfig)
	}
	wrapped := &storageControlClientWithRetry{
		raw:         rawClient,
		retryConfig: retryConfig,
	}
	// 2. Enable retries on mount if configured and supported
	if clientConfig != nil {
		wrapped.enableRetriesOnMount = clientConfig.EnableMountRetries
	}
	// 3. Wrap with retries on folder APIs if configured
	if state.folderRetries {
		wrapped.enableRetriesOnFolderAPIs = true
	}

	// 4. Wrap with billing project if configured
	if state.billingProject != "" {
		return &storageControlClientWithBillingProject{raw: wrapped, billingProject: state.billingProject}
	}
	return wrapped
}
