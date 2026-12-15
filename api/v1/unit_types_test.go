package v1

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnitsStatus_Units(t *testing.T) {
	t.Run("should return no units for empty status", func(t *testing.T) {
		assert.Empty(t, (&UnitsStatus{}).Units())
	})

	t.Run("should return all units with identifiers", func(t *testing.T) {
		status := UnitsStatus{
			GlobalConfig: &GlobalConfigStatus{
				State: UnitStateSucceeded, ProviderRef: &ProviderRef{Name: "backup-global-config"},
				FQDN: "ces.example.com", Domain: "example.com",
			},
			V2Dogus: &V2DogusUnitStatus{
				State: UnitStateSucceeded, ProviderRef: &ProviderRef{Name: "backup-doguv2"},
				Dogus: []DoguVersion{{Name: "redmine", Version: "5.1.0-1"}},
			},
			Dogus: []DoguUnitStatus{
				{Name: "scm", Version: "3.0.0-1", State: UnitStateFailed, Reason: "ProviderBackupFailed"},
				{Name: "jenkins", Version: "2.0.0-1", UnitStatus: UnitStatus{}},
				{Name: "nexus", Version: "3.0.0-1", State: UnitStateInconsistent, Reason: "TimeoutReached"},
			},
			Components: &ComponentsUnitStatus{State: UnitStateSucceeded, ProviderRef: &ProviderRef{Name: "backup-components"}},
		}

		expected := []IdentifiedUnitStatus{
			{Type: UnitTypeGlobalConfig, UnitStatus: status.GlobalConfig.UnitStatus},
			{Type: UnitTypeDoguV2, UnitStatus: status.V2Dogus.UnitStatus},
			{Type: UnitTypeDogu, Name: "scm", UnitStatus: status.Dogus[0].UnitStatus},
			{Type: UnitTypeDogu, Name: "jenkins", UnitStatus: status.Dogus[1].UnitStatus},
			{Type: UnitTypeDogu, Name: "nexus", UnitStatus: status.Dogus[2].UnitStatus},
			{Type: UnitTypeComponents, UnitStatus: status.Components.UnitStatus},
		}
		assert.Equal(t, expected, status.Units())
	})
}

func TestUnitsStatus_FailedUnits(t *testing.T) {
	status := UnitsStatus{
		GlobalConfig: &GlobalConfigStatus{State: UnitStateMissing, Reason: "NotStarted"},
		Dogus: []DoguUnitStatus{
			{Name: "scm", Version: "3.0.0-1", State: UnitStateFailed},
			{Name: "jenkins", Version: "2.0.0-1", State: UnitStateSucceeded},
			{Name: "ldap", Version: "2.6.0-1", UnitStatus: UnitStatus{}},
			{Name: "nexus", Version: "2.6.0-1", State: UnitStateInconsistent},
		},
	}

	actual := status.FailedUnits()

	require.Len(t, actual, 3)
	assert.Equal(t, UnitIdentifier{Type: UnitTypeGlobalConfig}, actual[0].UnitIdentifier)
	assert.Equal(t, UnitStateMissing, actual[0].State)
	assert.Equal(t, "NotStarted", actual[0].Reason)
	assert.Equal(t, UnitIdentifier{Type: UnitTypeDogu, Name: "scm"}, actual[1].UnitIdentifier)
	assert.Equal(t, UnitIdentifier{Type: UnitTypeDogu, Name: "nexus"}, actual[2].UnitIdentifier)
}

func TestBackupStatus_FailedUnits(t *testing.T) {
	status := BackupStatus{
		V2Dogus: &V2DogusUnitStatus{State: UnitStateMissing},
		Dogus:   []DoguUnitStatus{{Name: "scm", State: UnitStateSucceeded}}}

	actual := status.FailedUnits()

	require.Len(t, actual, 1)
	assert.Equal(t, UnitIdentifier{Type: UnitTypeDoguV2}, actual[0].UnitIdentifier)
}

func TestRestoreStatus_FailedUnits(t *testing.T) {
	status := RestoreStatus{
		Components: &ComponentsUnitStatus{State: UnitStateSucceeded},
		V2Dogus:    &V2DogusUnitStatus{State: UnitStateFailed},
		Dogus: []DoguUnitStatus{
			{Name: "nexus", State: UnitStateInconsistent},
			{Name: "scm", State: UnitStateFailed},
			{Name: "ldap", UnitStatus: UnitStatus{}},
		}}

	actual := status.FailedUnits()

	require.Len(t, actual, 3)
	assert.Equal(t, UnitIdentifier{Type: UnitTypeDoguV2}, actual[0].UnitIdentifier)
	assert.Equal(t, UnitIdentifier{Type: UnitTypeDogu, Name: "nexus"}, actual[1].UnitIdentifier)
	assert.Equal(t, UnitIdentifier{Type: UnitTypeDogu, Name: "scm"}, actual[2].UnitIdentifier)
}
