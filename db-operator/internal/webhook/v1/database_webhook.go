/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	ctrl "sigs.k8s.io/controller-runtime"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	databasev1 "github.com/nikhil-20/db-operator/api/v1"
)

// nolint:unused
// log is for logging in this package.
var databaselog = logf.Log.WithName("database-resource")

// type CustomDefaulter interface {
// 	Default(ctx context.Context, obj runtime.obj)
// }

// SetupDatabaseWebhookWithManager registers the webhook for Database in the manager.
func SetupDatabaseWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &databasev1.Database{}).
		WithValidator(&DatabaseValidator{}).
		WithDefaulter(&DatabaseCustomDefaulter{}).
		Complete()
}

var _ admission.Defaulter[*databasev1.Database] = &DatabaseCustomDefaulter{}

// TODO(user): EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!

// TODO(user): change verbs to "verbs=create;update;delete" if you want to enable deletion validation.
// NOTE: If you want to customise the 'path', use the flags '--defaulting-path' or '--validation-path'.
// +kubebuilder:webhook:path=/validate-database-db-operator-io-v1-database,mutating=false,failurePolicy=fail,sideEffects=None,groups=database.db-operator.io,resources=databases,verbs=create;update,versions=v1,name=vdatabase-v1.kb.io,admissionReviewVersions=v1

// DatabaseValidator struct is responsible for validating the Database resource
// when it is created, updated, or deleted.
//
// NOTE: The +kubebuilder:object:generate=false marker prevents controller-gen from generating DeepCopy methods,
// as this struct is used only for temporary operations and does not need to be deeply copied.
type DatabaseValidator struct {
	// TODO(user): Add more fields as needed for validation
}

type DatabaseCustomDefaulter struct{}

func (dc *DatabaseCustomDefaulter) Default(ctx context.Context, obj *databasev1.Database) error {
	databaselog.Info("Defaulting for Database", "name", obj.GetName())

	if obj.Spec.Image == "" {
		if obj.Namespace == "production" {
			obj.Spec.Image = "postgress:14"
		} else {
			obj.Spec.Image = "postgress:latest"
		}
	}

	if obj.Namespace == "production" {
		if obj.Spec.Replicas == nil {
			replicas := int32(3)
			obj.Spec.Replicas = &replicas
		}
	} else {
		if obj.Spec.Replicas == nil {
			replicas := int32(1)
			obj.Spec.Replicas = &replicas
		}
	}

	if obj.Spec.Storage.StorageClass == "" {
		obj.Spec.Storage.StorageClass = "standard"
	}

	if obj.Spec.Storage.Size == "" {
		if obj.Namespace == "production" {
			obj.Spec.Storage.Size = "10Gi"
		} else {
			obj.Spec.Storage.Size = "1Gi"
		}
	}

	// Adding Labels

	addingLabels(obj)

	return nil
}

func addingLabels(obj *databasev1.Database) {
	if obj.Labels == nil {
		obj.Labels = make(map[string]string)
	}

	if _, exists := obj.Labels["managed-by"]; !exists {
		obj.Labels["managed-by"] = "db-operator"
	}

	if obj.Annotations == nil {
		obj.Annotations = make(map[string]string)
	}

	if _, exists := obj.Annotations["database.example.com/version"]; !exists {
		obj.Annotations["database.example.com/version"] = "v1"
	}
}

// ValidateCreate implements admission.Validator so a webhook will be registered for the type Database.
func (v *DatabaseValidator) ValidateCreate(ctx context.Context, obj *databasev1.Database) (admission.Warnings, error) {
	databaselog.Info("Validation for Database upon creation", "name", obj.GetName())

	var errors []string

	if !strings.Contains(obj.Spec.Image, "postgress") {
		errors = append(errors, fmt.Sprintf("spec.image: must be a PostgreSQL image, got '%s'. Valid examples: postgres:14, postgres:13", obj.Spec.Image))
	}

	if obj.Spec.Replicas != nil && *obj.Spec.Replicas > 5 {
		if obj.Spec.Storage.Size == "10Gi" {
			errors = append(errors, fmt.Sprintf("spec.storage.size: when replicas > 5, storage must be >= 50Gi, got '%s'", obj.Spec.Storage.Size))
		}
	}

	if len(obj.Spec.DatabaseName) > 63 {
		errors = append(errors, fmt.Sprintf("spec.databaseName: must be <= 63 characters, got %d", len(obj.Spec.DatabaseName)))
	}

	if len(errors) > 0 {
		return nil, fmt.Errorf("validation failed: %s", strings.Join(errors, "; "))
	}

	return nil, nil
}

// ValidateUpdate implements admission.Validator so a webhook will be registered for the type Database.
func (v *DatabaseValidator) ValidateUpdate(ctx context.Context, oldObj, newObj *databasev1.Database) (admission.Warnings, error) {
	databaselog.Info("Validation for Database upon update", "name", newObj.GetName())

	var errors []string

	// Prevent reducing storage size
	oldSize := parseStorageSize(oldObj.Spec.Storage.Size)
	newSize := parseStorageSize(newObj.Spec.Storage.Size)

	if newSize < oldSize {
		errors = append(errors, fmt.Sprintf("spec.storage.size: cannot reduce storage from %s to %s", oldObj.Spec.Storage.Size, newObj.Spec.Storage.Size))
	}

	// Prevent changing database name
	if oldObj.Spec.DatabaseName != newObj.Spec.DatabaseName {
		errors = append(errors, fmt.Sprintf("spec.databaseName: cannot change from %s to %s", oldObj.Spec.DatabaseName, newObj.Spec.DatabaseName))
	}

	if len(errors) > 0 {
		return nil, fmt.Errorf("validation failed: %s", strings.Join(errors, "; "))
	}

	return nil, nil
}

// ValidateDelete implements admission.Validator so a webhook will be registered for the type Database.
func (v *DatabaseValidator) ValidateDelete(_ context.Context, obj *databasev1.Database) (admission.Warnings, error) {
	databaselog.Info("Validation for Database upon deletion", "name", obj.GetName())

	// TODO Deletion logic

	return nil, nil
}

// Helper function to parse storage size (e.g., "10Gi" -> 10)
func parseStorageSize(size string) int64 {
	if strings.HasSuffix(size, "Gi") {
		num := strings.TrimSuffix(size, "Gi")
		val, err := strconv.ParseInt(num, 10, 64)
		if err != nil {
			return 0
		}
		return val
	}
	if strings.HasSuffix(size, "Mi") {
		num := strings.TrimSuffix(size, "Mi")
		val, err := strconv.ParseInt(num, 10, 64)
		if err != nil {
			return 0
		}
		// Convert Mi to Gi equivalent (1/1024)
		return val / 1024
	}
	return 0
}
