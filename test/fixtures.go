package eon

import (
	openapiclient "github.com/eon-io/eon-sdk-go"
)

var (
	TestProjectID        = "cc4fe8ee-0c62-56f2-9fda-f27bc7753e55"
	TestAccountID        = "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
	TestBackupPolicyID   = "b2c3d4e5-f6a7-8901-bcde-f12345678901"
	TestResourceID       = "c3d4e5f6-a7b8-9012-cdef-123456789012"
	TestSnapshotID       = "d4e5f6a7-b8c9-0123-def1-234567890123"
	TestVaultID          = "e5f6a7b8-c9d0-1234-ef12-345678901234"
	TestRestoreJobID     = "f6a7b8c9-d0e1-2345-f123-456789012345"
	TestRestoreAccountID = "a7b8c9d0-e1f2-3456-1234-567890123456"
)

var (
	TestAWSAccountID  = "123456789012"
	TestAzureSubID    = "b8c9d0e1-f2a3-4567-2345-678901234567"
	TestAzureTenantID = "c9d0e1f2-a3b4-5678-3456-789012345678"
	TestGCPProjectID  = "my-gcp-project-12345"
)

func GetTestAWSSourceAccountAttrs() openapiclient.SourceAccountAttributesInput {
	attrs := openapiclient.NewSourceAccountAttributesInput(openapiclient.AWS)
	attrs.Aws = *openapiclient.NewNullableAwsSourceAccountAttributesInput(
		openapiclient.NewAwsSourceAccountAttributesInput(
			"arn:aws:iam::123456789012:role/EonBackupRole",
		),
	)
	return *attrs
}

func GetTestAzureSourceAccountAttrs() openapiclient.SourceAccountAttributesInput {
	return *openapiclient.NewSourceAccountAttributesInput(openapiclient.AZURE)
}

func GetTestGCPSourceAccountAttrs() openapiclient.SourceAccountAttributesInput {
	return *openapiclient.NewSourceAccountAttributesInput(openapiclient.GCP)
}

func GetTestAWSRestoreAccountAttrs() openapiclient.RestoreAccountAttributesInput {
	attrs := openapiclient.NewRestoreAccountAttributesInput(openapiclient.AWS)
	attrs.Aws = *openapiclient.NewNullableAwsRestoreAccountAttributesInput(
		openapiclient.NewAwsRestoreAccountAttributesInput(
			"arn:aws:iam::123456789012:role/EonRestoreRole",
		),
	)
	return *attrs
}

func GetTestAzureRestoreAccountAttrs() openapiclient.RestoreAccountAttributesInput {
	return *openapiclient.NewRestoreAccountAttributesInput(openapiclient.AZURE)
}

func GetTestGCPRestoreAccountAttrs() openapiclient.RestoreAccountAttributesInput {
	return *openapiclient.NewRestoreAccountAttributesInput(openapiclient.GCP)
}

func GetTestTagKeyValues() []openapiclient.TagKeyValue {
	tag1 := openapiclient.NewTagKeyValue("Environment")
	tag1.SetValue("Production")

	tag2 := openapiclient.NewTagKeyValue("Team")
	tag2.SetValue("Engineering")

	return []openapiclient.TagKeyValue{*tag1, *tag2}
}
