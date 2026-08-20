package operator

import (
	"fmt"
	"reflect"

	configv1 "github.com/openshift/api/config/v1"
	"github.com/openshift/library-go/pkg/crypto"
	"k8s.io/klog/v2"
)

const clusterAPIServerName = "cluster"

// tlsProfileState captures the TLS settings that affect the operator metrics server.
type tlsProfileState struct {
	adherence configv1.TLSAdherencePolicy
	profile   *configv1.TLSSecurityProfile
}

func (s tlsProfileState) equal(other tlsProfileState) bool {
	return s.adherence == other.adherence && reflect.DeepEqual(s.profile, other.profile)
}

// ApplyClusterTLSSecurityProfileToServingInfo updates servingInfo with the cluster
// TLS security profile when tlsAdherence requires this component to honor it.
func ApplyClusterTLSSecurityProfileToServingInfo(apiServer *configv1.APIServer, servingInfo *configv1.ServingInfo) {
	if apiServer == nil || servingInfo == nil {
		return
	}

	adherence := apiServer.Spec.TLSAdherence
	switch adherence {
	case configv1.TLSAdherencePolicyNoOpinion,
		configv1.TLSAdherencePolicyLegacyAdheringComponentsOnly,
		configv1.TLSAdherencePolicyStrictAllComponents:
	default:
		klog.Warningf("unrecognized tlsAdherence value %q on APIServer/%s, defaulting to Strict behavior for operator metrics TLS", adherence, clusterAPIServerName)
	}

	if !crypto.ShouldHonorClusterTLSProfile(adherence) {
		klog.Infof("tlsAdherence=%q, not applying cluster TLS security profile to operator metrics server", adherence)
		return
	}

	minTLSVersion, cipherSuites := securityProfileServingInfo(apiServer.Spec.TLSSecurityProfile)
	if len(minTLSVersion) > 0 {
		servingInfo.MinTLSVersion = minTLSVersion
	}
	if len(cipherSuites) > 0 {
		servingInfo.CipherSuites = cipherSuites
	}

	klog.Infof("tlsAdherence=%q, applied cluster TLS security profile to operator metrics server (minTLSVersion=%q, cipherSuites=%d)", adherence, servingInfo.MinTLSVersion, len(servingInfo.CipherSuites))
}

func securityProfileServingInfo(profile *configv1.TLSSecurityProfile) (string, []string) {
	profileType := crypto.DefaultTLSProfileType
	if profile != nil {
		profileType = profile.Type
	}

	var profileSpec *configv1.TLSProfileSpec
	switch profileType {
	case configv1.TLSProfileCustomType:
		if profile != nil && profile.Custom != nil {
			profileSpec = &profile.Custom.TLSProfileSpec
		}
	default:
		profileSpec = configv1.TLSProfiles[profileType]
	}

	if profileSpec == nil {
		profileSpec = configv1.TLSProfiles[crypto.DefaultTLSProfileType]
	}

	minTLSVersion := string(profileSpec.MinTLSVersion)
	if len(minTLSVersion) == 0 {
		minTLSVersion = crypto.TLSVersionToNameOrDie(crypto.DefaultTLSVersion())
	}

	return minTLSVersion, crypto.OpenSSLToIANACipherSuites(profileSpec.Ciphers)
}

func tlsProfileStateFromAPIServer(apiServer *configv1.APIServer) (tlsProfileState, error) {
	if apiServer == nil {
		return tlsProfileState{}, fmt.Errorf("apiServer is nil")
	}

	var profileCopy *configv1.TLSSecurityProfile
	if apiServer.Spec.TLSSecurityProfile != nil {
		profile := apiServer.Spec.TLSSecurityProfile.DeepCopy()
		profileCopy = profile
	}

	return tlsProfileState{
		adherence: apiServer.Spec.TLSAdherence,
		profile:   profileCopy,
	}, nil
}
