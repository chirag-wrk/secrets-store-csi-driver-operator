package operator

import (
	"testing"

	configv1 "github.com/openshift/api/config/v1"
)

func TestApplyClusterTLSSecurityProfileToServingInfo(t *testing.T) {
	intermediateMinTLS := string(configv1.TLSProfiles[configv1.TLSProfileIntermediateType].MinTLSVersion)
	intermediateCiphers := securityProfileServingInfo(&configv1.TLSSecurityProfile{Type: configv1.TLSProfileIntermediateType})

	cases := []struct {
		name               string
		apiServer          *configv1.APIServer
		initialMinTLS      string
		initialCipherCount int
		expectApplied      bool
		expectedMinTLS     string
	}{
		{
			name: "legacy adherence keeps defaults",
			apiServer: &configv1.APIServer{
				Spec: configv1.APIServerSpec{
					TLSAdherence: configv1.TLSAdherencePolicyLegacyAdheringComponentsOnly,
					TLSSecurityProfile: &configv1.TLSSecurityProfile{
						Type: configv1.TLSProfileModernType,
					},
				},
			},
			initialMinTLS:      "VersionTLS10",
			initialCipherCount: 1,
			expectApplied:      false,
			expectedMinTLS:     "VersionTLS10",
		},
		{
			name: "strict adherence applies modern profile",
			apiServer: &configv1.APIServer{
				Spec: configv1.APIServerSpec{
					TLSAdherence: configv1.TLSAdherencePolicyStrictAllComponents,
					TLSSecurityProfile: &configv1.TLSSecurityProfile{
						Type: configv1.TLSProfileModernType,
					},
				},
			},
			initialMinTLS:      intermediateMinTLS,
			initialCipherCount: len(intermediateCiphers),
			expectApplied:      true,
			expectedMinTLS:     string(configv1.TLSProfiles[configv1.TLSProfileModernType].MinTLSVersion),
		},
		{
			name: "unknown adherence defaults to strict behavior",
			apiServer: &configv1.APIServer{
				Spec: configv1.APIServerSpec{
					TLSAdherence: configv1.TLSAdherencePolicy("FutureMode"),
					TLSSecurityProfile: &configv1.TLSSecurityProfile{
						Type: configv1.TLSProfileIntermediateType,
					},
				},
			},
			initialMinTLS:      "VersionTLS10",
			initialCipherCount: 1,
			expectApplied:      true,
			expectedMinTLS:     intermediateMinTLS,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			servingInfo := &configv1.ServingInfo{
				MinTLSVersion: tc.initialMinTLS,
				CipherSuites:  make([]string, tc.initialCipherCount),
			}

			ApplyClusterTLSSecurityProfileToServingInfo(tc.apiServer, servingInfo)

			if servingInfo.MinTLSVersion != tc.expectedMinTLS {
				t.Fatalf("expected min TLS version %q, got %q", tc.expectedMinTLS, servingInfo.MinTLSVersion)
			}

			if tc.expectApplied {
				expectedCipherCount := len(securityProfileServingInfo(tc.apiServer.Spec.TLSSecurityProfile))
				if len(servingInfo.CipherSuites) != expectedCipherCount {
					t.Fatalf("expected %d cipher suites, got %d", expectedCipherCount, len(servingInfo.CipherSuites))
				}
			} else if len(servingInfo.CipherSuites) != tc.initialCipherCount {
				t.Fatalf("expected cipher suite count to remain %d, got %d", tc.initialCipherCount, len(servingInfo.CipherSuites))
			}
		})
	}
}

func TestTLSProfileStateEqual(t *testing.T) {
	profile := &configv1.TLSSecurityProfile{Type: configv1.TLSProfileModernType}
	left, err := tlsProfileStateFromAPIServer(&configv1.APIServer{
		Spec: configv1.APIServerSpec{
			TLSAdherence:       configv1.TLSAdherencePolicyStrictAllComponents,
			TLSSecurityProfile: profile,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	right, err := tlsProfileStateFromAPIServer(&configv1.APIServer{
		Spec: configv1.APIServerSpec{
			TLSAdherence:       configv1.TLSAdherencePolicyStrictAllComponents,
			TLSSecurityProfile: profile.DeepCopy(),
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !left.equal(right) {
		t.Fatal("expected equal TLS profile states")
	}

	right.adherence = configv1.TLSAdherencePolicyLegacyAdheringComponentsOnly
	if left.equal(right) {
		t.Fatal("expected different TLS profile states after adherence change")
	}
}
