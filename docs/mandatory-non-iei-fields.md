# Mandatory non-IEI field coverage in the CA full schema

Source: CA full 5GMM + 5GSM DescriptorSet, schema 2.2.0, registry v5, SHA-256 `6d965cb63a6ca289595fd124e7a8e3f0dda45fc00dd3b28ff831c44e6fa836f1`. Audit scope: all 58 messages and all 833 rules; this list is derived from field metadata and the message-type selector, not from field names or free text.

The scan classifies all **304** mandatory non-IEI fields. The fixed header contains **234** fields (through and including the message-type selector; this includes the wrapper fields and 38 spare half-octet fields). The mandatory imperative part after the selector contains **70** fields: **44** V fields and **26** LV/LV-E fields. The V block contains 36 message-valued mandatory IEs and 8 spare half-octet fields.

The schema's own row accounting counts 62 mandatory imperative IE rows (36 V + 26 LV/LV-E) and treats the spare half-octet rows separately. The engine keeps the 8 post-selector spare halves in the mandatory V block so they share their octet with the adjacent message-valued V field. No mandatory non-IEI field in this descriptor uses format T, TV, TLV or TLV-E.

## All mandatory non-IEI fields after the selector (70)

| Encoding order | Message | Field | Format | Value min octets | Value max octets | Value type |
|---:|---|---|---|---:|---:|---|
| 5 | `ca.protocol.nas.v1.AuthenticationFailure` | `five_gmm_cause` | V | 1 | 1 | `ca.protocol.nas.v1.FiveGmmCause` |
| 5 | `ca.protocol.nas.v1.AuthenticationRequest` | `ng_ksi` | V | 1 | 1 | `ca.protocol.nas.v1.NasKeySetIdentifier` |
| 6 | `ca.protocol.nas.v1.AuthenticationRequest` | `spare_half_octet_2` | V | 1 | 1 | `scalar` |
| 7 | `ca.protocol.nas.v1.AuthenticationRequest` | `abba` | LV | 2 | 255 | `ca.protocol.nas.v1.Abba` |
| 5 | `ca.protocol.nas.v1.AuthenticationResult` | `ng_ksi` | V | 1 | 1 | `ca.protocol.nas.v1.NasKeySetIdentifier` |
| 6 | `ca.protocol.nas.v1.AuthenticationResult` | `spare_half_octet_2` | V | 1 | 1 | `scalar` |
| 7 | `ca.protocol.nas.v1.AuthenticationResult` | `eap_message` | LV_E | 4 | 1500 | `ca.protocol.nas.v1.EapMessage` |
| 5 | `ca.protocol.nas.v1.ControlPlaneServiceRequest` | `control_plane_service_type` | V | 1 | 1 | `ca.protocol.nas.v1.ControlPlaneServiceType` |
| 6 | `ca.protocol.nas.v1.ControlPlaneServiceRequest` | `ng_ksi` | V | 1 | 1 | `ca.protocol.nas.v1.NasKeySetIdentifier` |
| 5 | `ca.protocol.nas.v1.DeregistrationRequestUeOriginating` | `de_registration_type` | V | 1 | 1 | `ca.protocol.nas.v1.DeRegistrationType` |
| 6 | `ca.protocol.nas.v1.DeregistrationRequestUeOriginating` | `ng_ksi` | V | 1 | 1 | `ca.protocol.nas.v1.NasKeySetIdentifier` |
| 7 | `ca.protocol.nas.v1.DeregistrationRequestUeOriginating` | `five_gs_mobile_identity` | LV_E | 4 | 65535 | `ca.protocol.nas.v1.FiveGsMobileIdentity` |
| 5 | `ca.protocol.nas.v1.DeregistrationRequestUeTerminated` | `de_registration_type` | V | 1 | 1 | `ca.protocol.nas.v1.DeRegistrationType` |
| 6 | `ca.protocol.nas.v1.DeregistrationRequestUeTerminated` | `spare_half_octet_2` | V | 1 | 1 | `scalar` |
| 5 | `ca.protocol.nas.v1.DlNasTransport` | `payload_container_type` | V | 1 | 1 | `ca.protocol.nas.v1.PayloadContainerType` |
| 6 | `ca.protocol.nas.v1.DlNasTransport` | `spare_half_octet_2` | V | 1 | 1 | `scalar` |
| 7 | `ca.protocol.nas.v1.DlNasTransport` | `payload_container` | LV_E | 1 | 65535 | `ca.protocol.nas.v1.PayloadContainer` |
| 5 | `ca.protocol.nas.v1.FiveGmmStatus` | `five_gmm_cause` | V | 1 | 1 | `ca.protocol.nas.v1.FiveGmmCause` |
| 5 | `ca.protocol.nas.v1.FiveGsmStatus` | `five_gsm_cause` | V | 1 | 1 | `ca.protocol.nas.v1.FiveGsmCause` |
| 5 | `ca.protocol.nas.v1.IdentityRequest` | `identity_type` | V | 1 | 1 | `ca.protocol.nas.v1.FiveGsIdentityType` |
| 6 | `ca.protocol.nas.v1.IdentityRequest` | `spare_half_octet_2` | V | 1 | 1 | `scalar` |
| 5 | `ca.protocol.nas.v1.IdentityResponse` | `mobile_identity` | LV_E | 1 | 65535 | `ca.protocol.nas.v1.FiveGsMobileIdentity` |
| 5 | `ca.protocol.nas.v1.NetworkSliceSpecificAuthenticationCommand` | `s_nssai` | LV | 1 | 4 | `ca.protocol.nas.v1.Snssai` |
| 6 | `ca.protocol.nas.v1.NetworkSliceSpecificAuthenticationCommand` | `eap_message` | LV_E | 4 | 1500 | `ca.protocol.nas.v1.EapMessage` |
| 5 | `ca.protocol.nas.v1.NetworkSliceSpecificAuthenticationComplete` | `s_nssai` | LV | 1 | 4 | `ca.protocol.nas.v1.Snssai` |
| 6 | `ca.protocol.nas.v1.NetworkSliceSpecificAuthenticationComplete` | `eap_message` | LV_E | 4 | 1500 | `ca.protocol.nas.v1.EapMessage` |
| 5 | `ca.protocol.nas.v1.NetworkSliceSpecificAuthenticationResult` | `s_nssai` | LV | 1 | 4 | `ca.protocol.nas.v1.Snssai` |
| 6 | `ca.protocol.nas.v1.NetworkSliceSpecificAuthenticationResult` | `eap_message` | LV_E | 4 | 1500 | `ca.protocol.nas.v1.EapMessage` |
| 5 | `ca.protocol.nas.v1.Notification` | `access_type` | V | 1 | 1 | `ca.protocol.nas.v1.AccessType` |
| 6 | `ca.protocol.nas.v1.Notification` | `spare_half_octet_2` | V | 1 | 1 | `scalar` |
| 5 | `ca.protocol.nas.v1.PduSessionAuthenticationCommand` | `eap_message` | LV_E | 4 | 1500 | `ca.protocol.nas.v1.EapMessage` |
| 5 | `ca.protocol.nas.v1.PduSessionAuthenticationComplete` | `eap_message` | LV_E | 4 | 1500 | `ca.protocol.nas.v1.EapMessage` |
| 5 | `ca.protocol.nas.v1.PduSessionEstablishmentAccept` | `selected_pdu_session_type` | V | 1 | 1 | `ca.protocol.nas.v1.PduSessionType` |
| 6 | `ca.protocol.nas.v1.PduSessionEstablishmentAccept` | `selected_ssc_mode` | V | 1 | 1 | `ca.protocol.nas.v1.SscMode` |
| 7 | `ca.protocol.nas.v1.PduSessionEstablishmentAccept` | `authorized_qos_rules` | LV_E | 4 | 65536 | `ca.protocol.nas.v1.RequestedQosRules` |
| 8 | `ca.protocol.nas.v1.PduSessionEstablishmentAccept` | `session_ambr` | LV | 6 | 6 | `ca.protocol.nas.v1.SessionAmbr` |
| 5 | `ca.protocol.nas.v1.PduSessionEstablishmentReject` | `five_gsm_cause` | V | 1 | 1 | `ca.protocol.nas.v1.FiveGsmCause` |
| 5 | `ca.protocol.nas.v1.PduSessionEstablishmentRequest` | `integrity_protection_maximum_data_rate` | V | 2 | 2 | `ca.protocol.nas.v1.IntegrityProtectionMaximumDataRate` |
| 5 | `ca.protocol.nas.v1.PduSessionModificationCommandReject` | `five_gsm_cause` | V | 1 | 1 | `ca.protocol.nas.v1.FiveGsmCause` |
| 5 | `ca.protocol.nas.v1.PduSessionModificationReject` | `five_gsm_cause` | V | 1 | 1 | `ca.protocol.nas.v1.FiveGsmCause` |
| 5 | `ca.protocol.nas.v1.PduSessionReleaseCommand` | `five_gsm_cause` | V | 1 | 1 | `ca.protocol.nas.v1.FiveGsmCause` |
| 5 | `ca.protocol.nas.v1.PduSessionReleaseReject` | `five_gsm_cause` | V | 1 | 1 | `ca.protocol.nas.v1.FiveGsmCause` |
| 5 | `ca.protocol.nas.v1.RegistrationAccept` | `five_gs_registration_result` | LV | 1 | 1 | `ca.protocol.nas.v1.FiveGsRegistrationResult` |
| 5 | `ca.protocol.nas.v1.RegistrationReject` | `five_gmm_cause` | V | 1 | 1 | `ca.protocol.nas.v1.FiveGmmCause` |
| 5 | `ca.protocol.nas.v1.RegistrationRequest` | `five_gs_registration_type` | V | 1 | 1 | `ca.protocol.nas.v1.FiveGsRegistrationType` |
| 6 | `ca.protocol.nas.v1.RegistrationRequest` | `ng_ksi` | V | 1 | 1 | `ca.protocol.nas.v1.NasKeySetIdentifier` |
| 7 | `ca.protocol.nas.v1.RegistrationRequest` | `five_gs_mobile_identity` | LV_E | 4 | 65535 | `ca.protocol.nas.v1.FiveGsMobileIdentity` |
| 5 | `ca.protocol.nas.v1.RelayAuthenticationRequest` | `prti` | V | 1 | 1 | `ca.protocol.nas.v1.ProSeRelayTransactionIdentity` |
| 6 | `ca.protocol.nas.v1.RelayAuthenticationRequest` | `eap_message` | LV_E | 5 | 1501 | `ca.protocol.nas.v1.EapMessage` |
| 5 | `ca.protocol.nas.v1.RelayAuthenticationResponse` | `prti` | V | 1 | 1 | `ca.protocol.nas.v1.ProSeRelayTransactionIdentity` |
| 6 | `ca.protocol.nas.v1.RelayAuthenticationResponse` | `eap_message` | LV_E | 4 | 1500 | `ca.protocol.nas.v1.EapMessage` |
| 5 | `ca.protocol.nas.v1.RelayKeyAccept` | `prti` | V | 1 | 1 | `ca.protocol.nas.v1.ProSeRelayTransactionIdentity` |
| 6 | `ca.protocol.nas.v1.RelayKeyAccept` | `relay_key_response_parameters` | LV_E | 49 | 65535 | `ca.protocol.nas.v1.RelayKeyResponseParameters` |
| 5 | `ca.protocol.nas.v1.RelayKeyReject` | `prti` | V | 1 | 1 | `ca.protocol.nas.v1.ProSeRelayTransactionIdentity` |
| 5 | `ca.protocol.nas.v1.RelayKeyRequest` | `prti` | V | 1 | 1 | `ca.protocol.nas.v1.ProSeRelayTransactionIdentity` |
| 6 | `ca.protocol.nas.v1.RelayKeyRequest` | `relay_key_request_parameters` | LV | 21 | 65536 | `ca.protocol.nas.v1.RelayKeyRequestParameters` |
| 5 | `ca.protocol.nas.v1.SecurityModeCommand` | `selected_nas_security_algorithms` | V | 1 | 1 | `ca.protocol.nas.v1.NasSecurityAlgorithms` |
| 6 | `ca.protocol.nas.v1.SecurityModeCommand` | `ng_ksi` | V | 1 | 1 | `ca.protocol.nas.v1.NasKeySetIdentifier` |
| 7 | `ca.protocol.nas.v1.SecurityModeCommand` | `spare_half_octet_2` | V | 1 | 1 | `scalar` |
| 8 | `ca.protocol.nas.v1.SecurityModeCommand` | `replayed_ue_security_capabilities` | LV | 2 | 8 | `ca.protocol.nas.v1.UeSecurityCapability` |
| 5 | `ca.protocol.nas.v1.SecurityModeReject` | `five_gmm_cause` | V | 1 | 1 | `ca.protocol.nas.v1.FiveGmmCause` |
| 5 | `ca.protocol.nas.v1.ServiceLevelAuthenticationCommand` | `service_level_aa_container` | LV_E | 3 | 65536 | `ca.protocol.nas.v1.ServiceLevelAaContainer` |
| 5 | `ca.protocol.nas.v1.ServiceLevelAuthenticationComplete` | `service_level_aa_container` | LV_E | 3 | 65536 | `ca.protocol.nas.v1.ServiceLevelAaContainer` |
| 5 | `ca.protocol.nas.v1.ServiceReject` | `five_gmm_cause` | V | 1 | 1 | `ca.protocol.nas.v1.FiveGmmCause` |
| 5 | `ca.protocol.nas.v1.ServiceRequest` | `ng_ksi` | V | 1 | 1 | `ca.protocol.nas.v1.NasKeySetIdentifier` |
| 6 | `ca.protocol.nas.v1.ServiceRequest` | `service_type` | V | 1 | 1 | `ca.protocol.nas.v1.ServiceType` |
| 7 | `ca.protocol.nas.v1.ServiceRequest` | `five_g_s_tmsi` | LV_E | 7 | 7 | `ca.protocol.nas.v1.FiveGsMobileIdentity` |
| 5 | `ca.protocol.nas.v1.UlNasTransport` | `payload_container_type` | V | 1 | 1 | `ca.protocol.nas.v1.PayloadContainerType` |
| 6 | `ca.protocol.nas.v1.UlNasTransport` | `spare_half_octet_2` | V | 1 | 1 | `scalar` |
| 7 | `ca.protocol.nas.v1.UlNasTransport` | `payload_container` | LV_E | 1 | 65535 | `ca.protocol.nas.v1.PayloadContainer` |

## Mandatory non-IEI LV / LV-E subset (26)

| Encoding order | Message | Field | Format | Value min octets | Value max octets | Value type |
|---:|---|---|---|---:|---:|---|
| 7 | `ca.protocol.nas.v1.AuthenticationRequest` | `abba` | LV | 2 | 255 | `ca.protocol.nas.v1.Abba` |
| 7 | `ca.protocol.nas.v1.AuthenticationResult` | `eap_message` | LV_E | 4 | 1500 | `ca.protocol.nas.v1.EapMessage` |
| 7 | `ca.protocol.nas.v1.DeregistrationRequestUeOriginating` | `five_gs_mobile_identity` | LV_E | 4 | 65535 | `ca.protocol.nas.v1.FiveGsMobileIdentity` |
| 7 | `ca.protocol.nas.v1.DlNasTransport` | `payload_container` | LV_E | 1 | 65535 | `ca.protocol.nas.v1.PayloadContainer` |
| 5 | `ca.protocol.nas.v1.IdentityResponse` | `mobile_identity` | LV_E | 1 | 65535 | `ca.protocol.nas.v1.FiveGsMobileIdentity` |
| 5 | `ca.protocol.nas.v1.NetworkSliceSpecificAuthenticationCommand` | `s_nssai` | LV | 1 | 4 | `ca.protocol.nas.v1.Snssai` |
| 6 | `ca.protocol.nas.v1.NetworkSliceSpecificAuthenticationCommand` | `eap_message` | LV_E | 4 | 1500 | `ca.protocol.nas.v1.EapMessage` |
| 5 | `ca.protocol.nas.v1.NetworkSliceSpecificAuthenticationComplete` | `s_nssai` | LV | 1 | 4 | `ca.protocol.nas.v1.Snssai` |
| 6 | `ca.protocol.nas.v1.NetworkSliceSpecificAuthenticationComplete` | `eap_message` | LV_E | 4 | 1500 | `ca.protocol.nas.v1.EapMessage` |
| 5 | `ca.protocol.nas.v1.NetworkSliceSpecificAuthenticationResult` | `s_nssai` | LV | 1 | 4 | `ca.protocol.nas.v1.Snssai` |
| 6 | `ca.protocol.nas.v1.NetworkSliceSpecificAuthenticationResult` | `eap_message` | LV_E | 4 | 1500 | `ca.protocol.nas.v1.EapMessage` |
| 5 | `ca.protocol.nas.v1.PduSessionAuthenticationCommand` | `eap_message` | LV_E | 4 | 1500 | `ca.protocol.nas.v1.EapMessage` |
| 5 | `ca.protocol.nas.v1.PduSessionAuthenticationComplete` | `eap_message` | LV_E | 4 | 1500 | `ca.protocol.nas.v1.EapMessage` |
| 7 | `ca.protocol.nas.v1.PduSessionEstablishmentAccept` | `authorized_qos_rules` | LV_E | 4 | 65536 | `ca.protocol.nas.v1.RequestedQosRules` |
| 8 | `ca.protocol.nas.v1.PduSessionEstablishmentAccept` | `session_ambr` | LV | 6 | 6 | `ca.protocol.nas.v1.SessionAmbr` |
| 5 | `ca.protocol.nas.v1.RegistrationAccept` | `five_gs_registration_result` | LV | 1 | 1 | `ca.protocol.nas.v1.FiveGsRegistrationResult` |
| 7 | `ca.protocol.nas.v1.RegistrationRequest` | `five_gs_mobile_identity` | LV_E | 4 | 65535 | `ca.protocol.nas.v1.FiveGsMobileIdentity` |
| 6 | `ca.protocol.nas.v1.RelayAuthenticationRequest` | `eap_message` | LV_E | 5 | 1501 | `ca.protocol.nas.v1.EapMessage` |
| 6 | `ca.protocol.nas.v1.RelayAuthenticationResponse` | `eap_message` | LV_E | 4 | 1500 | `ca.protocol.nas.v1.EapMessage` |
| 6 | `ca.protocol.nas.v1.RelayKeyAccept` | `relay_key_response_parameters` | LV_E | 49 | 65535 | `ca.protocol.nas.v1.RelayKeyResponseParameters` |
| 6 | `ca.protocol.nas.v1.RelayKeyRequest` | `relay_key_request_parameters` | LV | 21 | 65536 | `ca.protocol.nas.v1.RelayKeyRequestParameters` |
| 8 | `ca.protocol.nas.v1.SecurityModeCommand` | `replayed_ue_security_capabilities` | LV | 2 | 8 | `ca.protocol.nas.v1.UeSecurityCapability` |
| 5 | `ca.protocol.nas.v1.ServiceLevelAuthenticationCommand` | `service_level_aa_container` | LV_E | 3 | 65536 | `ca.protocol.nas.v1.ServiceLevelAaContainer` |
| 5 | `ca.protocol.nas.v1.ServiceLevelAuthenticationComplete` | `service_level_aa_container` | LV_E | 3 | 65536 | `ca.protocol.nas.v1.ServiceLevelAaContainer` |
| 7 | `ca.protocol.nas.v1.ServiceRequest` | `five_g_s_tmsi` | LV_E | 7 | 7 | `ca.protocol.nas.v1.FiveGsMobileIdentity` |
| 7 | `ca.protocol.nas.v1.UlNasTransport` | `payload_container` | LV_E | 1 | 65535 | `ca.protocol.nas.v1.PayloadContainer` |

The engine treats the mandatory V block through the derived bit layout (including shared half-octet fields); it decodes message-typed V values through their value-structure descriptors and reads LV/LV-E values with their one- or two-octet length prefix. The formal schema was not modified.

Some declared upper bounds in the table exceed what the one- or two-octet length indicator can represent (for example `65536` for an LV-E value). Those bounds are traceable to specification-conflict records in the schema and were not changed here. The engine bounds the length indicator by its width and fails closed when a value cannot fit; resolution is part of the later rule/message verification work, not this Load round.
