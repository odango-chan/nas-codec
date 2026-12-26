# NAS Context Key 清单（Issue #19 R1）

- 审计日期：2026-12-23
- 来源仓库：`odango-chan/ca-schemas`
- 来源文件：`packages/ca/protocol/nas/v1/nas_rules.proto`
- 来源分支：`main`
- 来源文件 Blob：`0167242a8aed6c623d0a514ac55a84fa26da373f`
- 范围：该文件中所有 `context_key` 与对应的 `context_description` / Rule ID
- 用途：区分协议规范的外部语义前置条件与 Codec 的 wire 编解码规则；不是 3GPP 业务合规性判定结果。

## 审计结论

| 项目 | 数量 |
|---|---:|
| 唯一 Context Key | 256 |
| Context Key 均明确标注为外部状态 / 外部前置条件 | 256 |
| 对应唯一 Rule ID | 258 |
| 缺少上述外部状态说明的 Key | 0 |

每个 Context Key 所属说明均明确指出：该值是调用方提供的外部状态 / 规范前置条件，并非从当前报文推导。其语义来源包括 UE 能力、之前是否提供过能力、S1/N1 迁移状态、会话类型、UE 请求意图及 UE/网络协商状态等。

这说明这些字段不是 Codec 为了确定 NAS 报文边界、IE 长度、位宽或字段布局所需要的输入。它们描述的是 TS 24.501 对某些 IE 适用条件的规范要求。基础 Codec 不应把它们作为 Decode / Encode 的必填参数，也不应通过当前字段是否存在来反推这些状态。

## 处理原则

1. 保留每条规则的 Rule ID、规范条款和原始说明，确保协议语义可追溯。
2. 将这类条件从基础 Codec 的强制执行路径分离；不删除规范要求，不把“未执行语义检查”表述为“协议验证通过”。
3. Codec 继续执行当前报文可确定的 wire 规则：消息分派、字段位置、IE 格式、长度、位宽、重复结构、报文边界及必要的内部一致性。
4. 不保留调用方 Context 作为基础 Decode / Encode 的阻断参数。
5. `evalContext.scopes` 是当前 Protobuf 消息树内部的父子 / 重复实例作用域，不属于本清单中的外部 Context，必须保留。
6. 对真正影响 wire 结构且无法从当前报文确定的条件，仍须明确拒绝；本清单中的外部业务条件不能被拿来替代结构判定。

## 逐项清单

| Context Key | Rule ID | TS 24.501 条款 |
|---|---|---|
| `5g_rg_for_aun3_device_performs_initial_registration` | `R-REGREQ-AUN3-INDICATION` | `8.2.6.42` |
| `5gmm_context_contains_service_gap_time_value` | `R-REGACC-T3447-VALUE` | `8.2.7.28` |
| `amf_accepts_mico_mode_and_active_time` | `R-REGACC-T3324-VALUE` | `8.2.7.30` |
| `amf_accepts_requested_ciot_5gs_optimization` | `R-REGACC-TRUNCATED-FIVE-G-S-TMSI-CONFIGURATION` | `8.2.7.37` |
| `amf_needs_acknowledgement_or_registration_from_ue` | `R-CFGUPDCMD-CONFIGURATION-UPDATE-INDICATION` | `8.2.19.2` |
| `amf_needs_to_provide_new_configured_nssai` | `R-CFGUPDCMD-CONFIGURED-NSSAI` | `8.2.19.15` |
| `amf_needs_to_provide_selected_eps_nas_security_algorithms` | `R-SECMODECMD-SELECTED-EPS-NAS-SECURITY-ALGORITHMS` | `8.2.25.4` |
| `amf_received_eap_success_message_from_ausf` | `R-RELAYKEYACC-EAP-MESSAGE` | `8.2.35.2` |
| `amf_receives_service_level_aa_payload_or_uuAA_mm_result_from_uas_nf` | `R-CFGUPDCMD-SERVICE-LEVEL-AA-CONTAINER` | `8.2.19.27` |
| `amf_requested_retransmission_of_initial_nas_message_in_security_mode_command` | `R-SECMODECOMP-NAS-MESSAGE-CONTAINER` | `8.2.26.3` |
| `amf_supports_and_accepts_peips_assistance_information` | `R-CFGUPDCMD-UPDATED-PEIPS-ASSISTANCE-INFORMATION` | `8.2.19.33` |
| `amf_supports_and_accepts_wus_assistance_information` | `R-REGACC-NEGOTIATED-WUS-ASSISTANCE-INFORMATION` | `8.2.7.39` |
| `amf_supports_n26_interface` | `R-SECMODECMD-SELECTED-EPS-NAS-SECURITY-ALGORITHMS` | `8.2.25.4` |
| `atsss_parameters_of_ma_pdu_session_modified` | `R-PDUSESSMODCMD-ATSSS-CONTAINER` | `8.3.9.11` |
| `authorized_qos_flow_descriptions_modified` | `R-PDUSESSMODCMD-AUTHORIZED-QOS-FLOW-DESCRIPTIONS` | `8.3.9.8` |
| `authorized_qos_rules_modified` | `R-PDUSESSMODCMD-AUTHORIZED-QOS-RULES` | `8.3.9.6` |
| `both_ue_and_network_support_racs` | `R-REGACC-UE-RADIO-CAPABILITY-ID`, `R-REGACC-UE-RADIO-CAPABILITY-ID-DELETION-INDICATION`, `R-CFGUPDCMD-UE-RADIO-CAPABILITY-ID`, `R-CFGUPDCMD-UE-RADIO-CAPABILITY-ID-DELETION-INDICATION` | `8.2.19.21`, `8.2.19.22`, `8.2.7.32`, `8.2.7.33` |
| `capability_not_previously_provided_in_ue_requested_modification` | `R-MODREQ-MAX-PACKET-FILTERS`, `R-MODREQ-ALWAYS-ON-REQUESTED`, `R-MODREQ-INTEGRITY-MAX-DATA-RATE` | `8.3.7.4`, `8.3.7.5`, `8.3.7.6` |
| `configuration_update_command_sent_over_3gpp_access` | `R-CFGUPDCMD-NSAG-INFORMATION` | `8.2.19.34` |
| `congestion_control_for_control_plane_user_data_active` | `R-REGACC-T3448-VALUE`, `R-SERVICEACC-T3448-VALUE`, `R-SERVICEREJ-T3448-VALUE` | `8.2.17.6`, `8.2.18.5`, `8.2.7.29` |
| `cp_ciot_5gs_optimization_selected` | `R-PDUSESSESTACC-IP-HEADER-COMPRESSION-CONFIGURATION`, `R-PDUSESSESTACC-ETHERNET-HEADER-COMPRESSION-CONFIGURATION` | `8.3.2.17`, `8.3.2.18` |
| `cp_service_request_is_response_to_non_3gpp_paging_or_notification` | `R-CPSERVICEREQ-ALLOWED-PDU-SESSION-STATUS` | `8.2.30.11` |
| `eap_message_contains_eap_success` | `R-AUTHRES-ABBA`, `R-AUTHRES-AUN3-DEVICE-SECURITY-KEY`, `R-SECMODECMD-ABBA`, `R-SECMODECMD-AUN3-DEVICE-SECURITY-KEY` | `8.2.25.7`, `8.2.25.9`, `8.2.3.2`, `8.2.3.3` |
| `eap_request_received_in_related_authentication_request` | `R-AUTHRESP-EAP-MESSAGE` | `8.2.2.3` |
| `eap_success_sent_as_part_of_eap_based_primary_authentication` | `R-SECMODECMD-EAP-MESSAGE` | `8.2.25.6` |
| `eps_interworking_supported_for_pdu_session` | `R-PDUSESSESTACC-MAPPED-EPS-BEARER-CONTEXTS`, `R-PDUSESSMODCMD-MAPPED-EPS-BEARER-CONTEXTS` | `8.3.2.7`, `8.3.9.7` |
| `eps_security_context_and_valid_4g_guti_available` | `R-REGREQ-EPS-NAS-MESSAGE-CONTAINER` | `8.2.6.16` |
| `external_dn_authenticated_ue_using_eap_successfully` | `R-PDUSESSAUTHRES-EAP-MESSAGE` | `8.3.6.2` |
| `external_dn_reauthentication_completed_unsuccessfully` | `R-PDUSESSRELCMD-EAP-MESSAGE` | `8.3.14.3` |
| `external_dn_successfully_authenticated_ue_using_eap` | `R-PDUSESSESTACC-EAP-MESSAGE` | `8.3.2.8` |
| `external_dn_unsuccessfully_authenticated_ue_using_eap` | `R-PDUSESSESTREJ-EAP-MESSAGE` | `8.3.3.4` |
| `five_g_guti_assigned_by_other_snpn_than_registration_snpn` | `R-REGREQ-NID` | `8.2.6.36` |
| `general_nas_level_mm_congestion_control_active` | `R-REGREJ-T3346-VALUE`, `R-DEREGREQUETERM-T3346-VALUE`, `R-SERVICEREJ-T3346-VALUE` | `8.2.14.3`, `8.2.18.3`, `8.2.9.2` |
| `imeisv_not_available` | `R-SECMODECOMP-NON-IMEISV-PEI` | `8.2.26.4` |
| `imeisv_requested_in_security_mode_command` | `R-SECMODECOMP-IMEISV`, `R-SECMODECOMP-NON-IMEISV-PEI` | `8.2.26.2`, `8.2.26.4` |
| `initial_nas_message_failed_integrity_check_at_amf` | `R-SECMODECMD-ADDITIONAL-FIVE-G-SECURITY-INFORMATION` | `8.2.25.5` |
| `inter_system_change_single_registration_with_valid_5g_guti` | `R-REGREQ-ADDITIONAL-GUTI` | `8.2.6.12` |
| `ma_pdu_session_establishment_procedure_failed` | `R-PDUSESSESTREJ-ATSSS-CONTAINER` | `8.3.3.8` |
| `mac_address_or_eui64_available` | `R-SECMODECOMP-NON-IMEISV-PEI` | `8.2.26.4` |
| `mapped_eps_bearer_contexts_modified` | `R-PDUSESSMODCMD-MAPPED-EPS-BEARER-CONTEXTS` | `8.3.9.7` |
| `message_conveys_eap_failure` | `R-AUTHREJ-EAP-MESSAGE`, `R-REGACC-EAP-MESSAGE`, `R-REGREJ-EAP-MESSAGE`, `R-SERVICEACC-EAP-MESSAGE`, `R-SERVICEREJ-EAP-MESSAGE`, `R-RELAYKEYREJ-EAP-MESSAGE` | `8.2.17.5`, `8.2.18.4`, `8.2.36.2`, `8.2.5.2`, `8.2.7.22`, `8.2.9.4` |
| `message_is_initial_nas_message` | `R-DEREGREQUEORIG-NAS-MESSAGE-CONTAINER`, `R-SERVICEREQ-NAS-MESSAGE-CONTAINER`, `R-CPSERVICEREQ-NAS-MESSAGE-CONTAINER` | `8.2.12.3`, `8.2.16.5`, `8.2.30.9` |
| `message_provided_to_5g_rg_for_aun3_device` | `R-AUTHRES-AUN3-DEVICE-SECURITY-KEY`, `R-SECMODECMD-AUN3-DEVICE-SECURITY-KEY` | `8.2.25.9`, `8.2.3.3` |
| `message_sent_via_satellite_ngran_access` | `R-REGACC-FORBIDDEN-TAIS-FOR-THE-LIST-OF-FIVE-GS-FORBIDDEN-TRACKING-AREAS-FOR-ROAMING`, `R-REGACC-FORBIDDEN-TAIS-FOR-THE-LIST-OF-FIVE-GS-FORBIDDEN-TRACKING-AREAS-FOR-REGIONAL-PROVISION-OF-SERVICE`, `R-REGREJ-FORBIDDEN-TAIS-FOR-THE-LIST-OF-FIVE-GS-FORBIDDEN-TRACKING-AREAS-FOR-ROAMING`, `R-REGREJ-FORBIDDEN-TAIS-FOR-THE-LIST-OF-FIVE-GS-FORBIDDEN-TRACKING-AREAS-FOR-REGIONAL-PROVISION-OF-SERVICE`, `R-DEREGREQUETERM-FORBIDDEN-TAIS-FOR-THE-LIST-OF-FIVE-GS-FORBIDDEN-TRACKING-AREAS-FOR-ROAMING`, `R-DEREGREQUETERM-FORBIDDEN-TAIS-FOR-THE-LIST-OF-FIVE-GS-FORBIDDEN-TRACKING-AREAS-FOR-REGIONAL-PROVISION-OF-SERVICE`, `R-SERVICEACC-FORBIDDEN-TAIS-FOR-THE-LIST-OF-FIVE-GS-FORBIDDEN-TRACKING-AREAS-FOR-ROAMING`, `R-SERVICEACC-FORBIDDEN-TAIS-FOR-THE-LIST-OF-FIVE-GS-FORBIDDEN-TRACKING-AREAS-FOR-REGIONAL-PROVISION-OF-SERVICE`, `R-SERVICEREJ-FORBIDDEN-TAIS-FOR-THE-LIST-OF-FIVE-GS-FORBIDDEN-TRACKING-AREAS-FOR-ROAMING`, `R-SERVICEREJ-FORBIDDEN-TAIS-FOR-THE-LIST-OF-FIVE-GS-FORBIDDEN-TRACKING-AREAS-FOR-REGIONAL-PROVISION-OF-SERVICE` | `8.2.14.10`, `8.2.14.9`, `8.2.17.8`, `8.2.17.9`, `8.2.18.10`, `8.2.18.11`, `8.2.7.48`, `8.2.7.49`, `8.2.9.11`, `8.2.9.12` |
| `musim_ue_requests_nas_signalling_connection_release` | `R-REGREQ-UE-REQUEST-TYPE` | `8.2.6.34` |
| `musim_ue_requests_nas_signalling_connection_release_or_rejects_paging` | `R-SERVICEREQ-UE-REQUEST-TYPE`, `R-CPSERVICEREQ-UE-REQUEST-TYPE` | `8.2.16.6`, `8.2.30.12` |
| `network_assigns_new_allowed_nssai` | `R-CFGUPDCMD-ALLOWED-NSSAI` | `8.2.19.5` |
| `network_assigns_or_deletes_cag_information_list` | `R-REGACC-EXTENDED-CAG-INFORMATION-LIST`, `R-REGREJ-EXTENDED-CAG-INFORMATION-LIST`, `R-DEREGREQUETERM-EXTENDED-CAG-INFORMATION-LIST`, `R-SERVICEREJ-EXTENDED-CAG-INFORMATION-LIST`, `R-CFGUPDCMD-EXTENDED-CAG-INFORMATION-LIST` | `8.2.14.7`, `8.2.18.8`, `8.2.19.32`, `8.2.7.50`, `8.2.9.9` |
| `network_configured_to_provide_truncated_5g_s_tmsi_configuration` | `R-REGACC-TRUNCATED-FIVE-G-S-TMSI-CONFIGURATION`, `R-CFGUPDCMD-TRUNCATED-FIVE-G-S-TMSI-CONFIGURATION` | `8.2.19.24`, `8.2.7.37` |
| `network_conveys_port_management_information_container` | `R-PDUSESSMODCMD-PORT-MANAGEMENT-INFORMATION-CONTAINER` | `8.3.9.13` |
| `network_decides_to_inform_always_on_pdu_session` | `R-PDUSESSESTACC-ALWAYS-ON-PDU-SESSION-INDICATION`, `R-PDUSESSMODCMD-ALWAYS-ON-PDU-SESSION-INDICATION` | `8.3.2.6`, `8.3.9.5` |
| `network_determines_ecn_marking_for_l4s` | `R-PDUSESSESTACC-ECN-MARKING-FOR-L4S-INDICATION`, `R-PDUSESSMODCMD-ECN-MARKING-FOR-L4S-INDICATION` | `8.3.2.23`, `8.3.9.21` |
| `network_determines_pdu_session_is_control_plane_ciot_only` | `R-PDUSESSESTACC-CONTROL-PLANE-ONLY-INDICATION` | `8.3.2.16` |
| `network_generated_eps_bearer_context_status_during_s1_to_n1_change` | `R-REGACC-EPS-BEARER-CONTEXT-STATUS` | `8.2.7.26` |
| `network_indicated_interworking_without_n26_not_supported` | `R-REGREQ-EPS-NAS-MESSAGE-CONTAINER` | `8.2.6.16` |
| `network_indicates_5gsm_network_feature_support` | `R-PDUSESSESTACC-FIVE-GSM-NETWORK-FEATURE-SUPPORT` | `8.3.2.12` |
| `network_indicates_cp_ciot_5gs_and_ethernet_header_compression_supported` | `R-PDUSESSESTREQ-ETHERNET-HEADER-COMPRESSION-CONFIGURATION` | `8.3.1.14` |
| `network_indicates_cp_ciot_5gs_and_ip_header_compression_supported` | `R-PDUSESSESTREQ-IP-HEADER-COMPRESSION-CONFIGURATION` | `8.3.1.10` |
| `network_indicates_emergency_number_usage_via_non_3gpp_access` | `R-REGACC-NON-3GPP-NW-POLICIES` | `8.2.7.26` |
| `network_indicates_max_uplink_control_plane_data_rate` | `R-PDUSESSESTACC-SERVING-PLMN-RATE-CONTROL`, `R-PDUSESSMODCMD-SERVING-PLMN-RATE-CONTROL` | `8.3.2.14`, `8.3.9.14` |
| `network_knows_ue_will_not_treat_type_6_ie_as_unknown_comprehension_required` | `R-REGACC-REGISTRATION-ACCEPT-TYPE-6-IE-CONTAINER` | `8.2.7.54` |
| `network_needs_to_assign_ue_radio_capability_id` | `R-REGACC-UE-RADIO-CAPABILITY-ID`, `R-CFGUPDCMD-UE-RADIO-CAPABILITY-ID` | `8.2.19.21`, `8.2.7.32` |
| `network_needs_to_indicate_active_pdu_sessions` | `R-REGACC-PDU-SESSION-STATUS`, `R-SERVICEACC-PDU-SESSION-STATUS`, `R-SERVICEREJ-PDU-SESSION-STATUS` | `8.2.17.2`, `8.2.18.2`, `8.2.7.9` |
| `network_needs_to_indicate_non_3gpp_deregistration_timer_value` | `R-REGACC-NON-3GPP-DE-REGISTRATION-TIMER-VALUE` | `8.2.7.17` |
| `network_needs_to_inform_ue_about_access_identity_1_validity` | `R-CFGUPDCMD-PRIORITY-INDICATOR` | `8.2.19.35` |
| `network_needs_to_provide_horizontal_derivation_parameter` | `R-SECMODECMD-ADDITIONAL-FIVE-G-SECURITY-INFORMATION` | `8.2.25.5` |
| `network_needs_to_provide_lp_wusps_assistance_information` | `R-REGACC-NEGOTIATED-LP-WUSPS-ASSISTANCE-INFORMATION` | `8.2.7.63` |
| `network_needs_to_provide_peips_assistance_information` | `R-REGACC-NEGOTIATED-PEIPS-ASSISTANCE-INFORMATION` | `8.2.7.42` |
| `network_needs_to_provide_unavailability_period_parameters` | `R-REGACC-UNAVAILABILITY-CONFIGURATION` | `8.2.7.59` |
| `network_needs_to_send_ciphering_key_data_for_ciphered_broadcast_assistance_data` | `R-REGACC-CIPHERING-KEY-DATA` | `8.2.7.35` |
| `network_needs_to_trigger_deletion_of_ue_radio_capability_ids` | `R-REGACC-UE-RADIO-CAPABILITY-ID-DELETION-INDICATION`, `R-CFGUPDCMD-UE-RADIO-CAPABILITY-ID-DELETION-INDICATION` | `8.2.19.22`, `8.2.7.33` |
| `network_needs_to_update_lp_wusps_assistance_information` | `R-CFGUPDCMD-UPDATED-LP-WUSPS-ASSISTANCE-INFORMATION` | `8.2.19.47` |
| `network_needs_to_update_peips_assistance_information` | `R-CFGUPDCMD-UPDATED-PEIPS-ASSISTANCE-INFORMATION` | `8.2.19.33` |
| `network_performs_psa_relocation_for_ssc_mode_3` | `R-PDUSESSMODCMD-FIVE-GSM-CAUSE` | `8.3.9.2` |
| `network_provides_alternative_snssai_for_ssc_mode_1_or_3_pdu_session` | `R-PDUSESSMODCMD-ALTERNATIVE-S-NSSAI` | `8.3.9.18` |
| `network_provides_authorized_qos_flow_descriptions` | `R-PDUSESSESTACC-AUTHORIZED-QOS-FLOW-DESCRIPTIONS` | `8.3.2.9` |
| `network_provides_default_snssai_not_subject_to_nssaa_when_no_requested_nssai_allowed` | `R-REGACC-ALLOWED-NSSAI` | `8.2.7.5` |
| `network_provides_n3qai` | `R-PDUSESSESTACC-N3QAI`, `R-PDUSESSMODCMD-N3QAI` | `8.3.2.21`, `8.3.9.19` |
| `network_provides_new_configured_nssai_for_current_plmn_or_snpn` | `R-REGACC-CONFIGURED-NSSAI` | `8.2.7.7` |
| `network_provides_nsag_information` | `R-REGACC-NSAG-INFORMATION`, `R-CFGUPDCMD-NSAG-INFORMATION` | `8.2.19.34`, `8.2.7.51` |
| `network_provides_rq_timer_value` | `R-PDUSESSESTACC-RQ-TIMER-VALUE`, `R-PDUSESSMODCMD-RQ-TIMER-VALUE` | `8.3.2.4`, `8.3.9.4` |
| `network_provides_ul_pdu_set_protocol_description` | `R-PDUSESSESTACC-PROTOCOL-DESCRIPTION`, `R-PDUSESSMODCMD-PROTOCOL-DESCRIPTION` | `8.3.2.22`, `8.3.9.20` |
| `network_registers_ue_over_non_3gpp_access` | `R-REGACC-NON-3GPP-DE-REGISTRATION-TIMER-VALUE` | `8.2.7.17` |
| `network_rejects_requested_snssais` | `R-REGACC-EXTENDED-REJECTED-NSSAI`, `R-REGREJ-EXTENDED-REJECTED-NSSAI` | `8.2.7.40`, `8.2.9.7` |
| `network_rejects_snssais` | `R-DEREGREQUETERM-EXTENDED-REJECTED-NSSAI` | `8.2.14.6` |
| `network_rejects_snssais_previously_allowed_or_pending` | `R-CFGUPDCMD-EXTENDED-REJECTED-NSSAI` | `8.2.19.26` |
| `network_releases_user_plane_resources_of_ma_pdu_session_over_one_access_type` | `R-PDUSESSRELCMD-ACCESS-TYPE` | `8.3.14.6` |
| `network_removes_ue_from_mbs_sessions` | `R-PDUSESSMODCMD-RECEIVED-MBS-CONTAINER` | `8.3.9.16` |
| `network_requests_ue_to_register_without_releasing_n1_connection` | `R-CFGUPDCMD-ADDITIONAL-CONFIGURATION-INDICATION` | `8.2.19.25` |
| `network_supports_and_accepts_mico_mode` | `R-REGACC-MICO-INDICATION` | `8.2.7.13` |
| `network_supports_edrx_and_accepts_its_use` | `R-REGACC-NEGOTIATED-EXTENDED-DRX-PARAMETERS` | `8.2.7.27` |
| `network_supports_n26_interface` | `R-REGACC-EPS-BEARER-CONTEXT-STATUS` | `8.2.7.26` |
| `network_transmits_protocol_data` | `R-PDUSESSESTACC-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS`, `R-PDUSESSESTREJ-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS`, `R-PDUSESSAUTHCMD-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS`, `R-PDUSESSAUTHRES-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS`, `R-PDUSESSMODREJ-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS`, `R-PDUSESSMODCMD-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS`, `R-PDUSESSRELREJ-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS`, `R-PDUSESSRELCMD-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS` | `8.3.13.2`, `8.3.14.4`, `8.3.2.10`, `8.3.3.5`, `8.3.4.2`, `8.3.6.3`, `8.3.8.3`, `8.3.9.9` |
| `network_triggers_reestablishment_with_alternative_snssai_in_ssc_mode_1_or_2` | `R-PDUSESSRELCMD-ALTERNATIVE-S-NSSAI` | `8.3.14.8` |
| `network_updates_mbs_security_information` | `R-PDUSESSMODCMD-RECEIVED-MBS-CONTAINER` | `8.3.9.16` |
| `network_updates_mbs_service_area` | `R-PDUSESSMODCMD-RECEIVED-MBS-CONTAINER` | `8.3.9.16` |
| `network_updates_snssai_time_validity_information` | `R-REGACC-S-NSSAI-TIME-VALIDITY-INFORMATION` | `8.2.7.58` |
| `network_wants_to_indicate_ue_registered_for_emergency_services` | `R-CFGUPDCMD-FIVE-GS-REGISTRATION-RESULT` | `8.2.19.23` |
| `network_wishes_to_renegotiate_ethernet_header_compression` | `R-PDUSESSMODCMD-ETHERNET-HEADER-COMPRESSION-CONFIGURATION` | `8.3.9.15` |
| `network_wishes_to_renegotiate_ip_header_compression` | `R-PDUSESSMODCMD-IP-HEADER-COMPRESSION-CONFIGURATION` | `8.3.9.12` |
| `nssaa_completed_for_requested_snssai` | `R-REGACC-ALLOWED-NSSAI` | `8.2.7.5` |
| `nssai_inclusion_mode_required_by_operator_policy` | `R-REGACC-NSSAI-INCLUSION-MODE` | `8.2.7.23` |
| `payload_container_contains_pdu_session_establishment_or_modification_request_not_for_ps_data_off_status_change` | `R-ULNASTRANSPORT-REQUEST-TYPE` | `8.2.10.4` |
| `payload_container_contains_uplink_payload_not_forwarded` | `R-DLNASTRANSPORT-FIVE-GMM-CAUSE` | `8.2.11.4` |
| `pdn_connection_established_in_s1_mode_and_moved_to_n1` | `R-MODREQ-MAX-PACKET-FILTERS`, `R-MODREQ-ALWAYS-ON-REQUESTED`, `R-MODREQ-INTEGRITY-MAX-DATA-RATE` | `8.3.7.4`, `8.3.7.5`, `8.3.7.6` |
| `pdu_session_is_ma_pdu_session` | `R-PDUSESSESTACC-ATSSS-CONTAINER` | `8.3.2.15` |
| `pdu_session_is_non_emergency` | `R-PDUSESSESTACC-S-NSSAI`, `R-PDUSESSESTACC-DNN` | `8.3.2.11`, `8.3.2.5` |
| `pdu_session_type_is_ip_or_ethernet` | `R-MODREQ-MAX-PACKET-FILTERS` | `8.3.7.4` |
| `procedure_is_5g_aka_authentication` | `R-AUTHREQ-AUTHENTICATION-PARAMETER-RAND`, `R-AUTHREQ-AUTHENTICATION-PARAMETER-AUTN`, `R-AUTHRESP-AUTHENTICATION-RESPONSE-PARAMETER`, `R-AUTHFAIL-AUTHENTICATION-FAILURE-PARAMETER` | `8.2.1.2`, `8.2.1.3`, `8.2.2.2`, `8.2.4.2` |
| `procedure_is_eap_based_primary_authentication` | `R-AUTHREQ-EAP-MESSAGE` | `8.2.1.5` |
| `registration_accept_is_part_of_emergency_registration` | `R-REGACC-EAP-MESSAGE` | `8.2.7.22` |
| `registration_procedure_over_3gpp_access` | `R-REGACC-T3512-VALUE` | `8.2.7.16` |
| `registration_procedure_over_non_3gpp_access` | `R-REGACC-NON-3GPP-NW-POLICIES` | `8.2.7.26` |
| `registration_request_is_initial_nas_message` | `R-REGREQ-NAS-MESSAGE-CONTAINER` | `8.2.6.21` |
| `registration_request_is_response_to_non_3gpp_paging` | `R-REGREQ-ALLOWED-PDU-SESSION-STATUS` | `8.2.6.13` |
| `registration_type_in_request_is_periodic_registration_updating` | `R-REGACC-T3512-VALUE` | `8.2.7.16` |
| `requested_nssai_created_from_default_configured_nssai` | `R-REGREQ-NETWORK-SLICING-INDICATION` | `8.2.6.19` |
| `requested_nssai_has_snssai_allowed_by_amf` | `R-REGACC-ALLOWED-NSSAI` | `8.2.7.5` |
| `selected_pdu_session_type_differs_from_requested` | `R-PDUSESSESTACC-FIVE-GSM-CAUSE` | `8.3.2.2` |
| `sender_is_wagf_acting_on_behalf_of_fn_rg` | `R-PDUSESSESTREQ-SUGGESTED-INTERFACE-IDENTIFIER` | `8.3.1.15` |
| `service_accept_sent_to_ue_registered_for_emergency_services` | `R-SERVICEACC-EAP-MESSAGE` | `8.2.17.5` |
| `service_level_aa_procedure_completed_successfully_by_external_dn` | `R-PDUSESSESTACC-SERVICE-LEVEL-AA-CONTAINER` | `8.3.2.19` |
| `service_level_aa_procedure_completed_unsuccessfully_by_external_dn` | `R-PDUSESSESTREJ-SERVICE-LEVEL-AA-CONTAINER` | `8.3.3.7` |
| `service_level_aa_reauthentication_completed_successfully_by_external_dn` | `R-PDUSESSMODCMD-SERVICE-LEVEL-AA-CONTAINER` | `8.3.9.17` |
| `service_level_aa_reauthentication_completed_unsuccessfully_by_external_dn` | `R-PDUSESSRELCMD-SERVICE-LEVEL-AA-CONTAINER` | `8.3.14.7` |
| `service_request_is_response_to_non_3gpp_paging_or_notification` | `R-SERVICEREQ-ALLOWED-PDU-SESSION-STATUS` | `8.2.16.4` |
| `session_ambr_modified` | `R-PDUSESSMODCMD-SESSION-AMBR` | `8.3.9.3` |
| `smf_received_snssai_from_amf_for_pdu_session` | `R-PDUSESSESTACC-S-NSSAI` | `8.3.2.5` |
| `there_exist_pdu_sessions_whose_user_plane_resources_cannot_be_reestablished` | `R-REGACC-PDU-SESSION-REACTIVATION-RESULT-ERROR-CAUSE`, `R-SERVICEACC-PDU-SESSION-REACTIVATION-RESULT-ERROR-CAUSE` | `8.2.17.4`, `8.2.7.11` |
| `ue_5gsm_capabilities_relevant_for_pdu_session` | `R-PDUSESSESTREQ-FIVE-GSM-CAPABILITY` | `8.3.1.5` |
| `ue_acts_as_prose_layer_3_relay_ue_with_disconnected_remote_ue` | `R-REMOTEUEREPORT-REMOTE-UE-CONTEXT-DISCONNECTED` | `8.3.19.3` |
| `ue_acts_as_prose_layer_3_relay_ue_with_newly_connected_remote_ue` | `R-REMOTEUEREPORT-REMOTE-UE-CONTEXT-CONNECTED` | `8.3.19.2` |
| `ue_and_network_support_cp_ciot_5gs_and_ethernet_header_compression` | `R-MODREQ-ETHERNET-HEADER-COMPRESSION`, `R-PDUSESSMODCMD-ETHERNET-HEADER-COMPRESSION-CONFIGURATION` | `8.3.7.13`, `8.3.9.15` |
| `ue_and_network_support_cp_ciot_5gs_and_ip_header_compression` | `R-MODREQ-IP-HEADER-COMPRESSION`, `R-PDUSESSMODCMD-IP-HEADER-COMPRESSION-CONFIGURATION` | `8.3.7.12`, `8.3.9.12` |
| `ue_can_provide_alternative_snssai_associated_with_snssai_to_be_replaced` | `R-ULNASTRANSPORT-ALTERNATIVE-S-NSSAI` | `8.2.10.11` |
| `ue_conveys_port_management_information_container` | `R-MODREQ-PORT-MGMT-CONTAINER`, `R-PDUSESSMODCOMP-PORT-MANAGEMENT-INFORMATION-CONTAINER` | `8.3.10.3`, `8.3.7.11` |
| `ue_does_not_have_active_emergency_pdu_session` | `R-REGACC-NEGOTIATED-WUS-ASSISTANCE-INFORMATION` | `8.2.7.39` |
| `ue_does_not_have_valid_5g_nas_security_context_during_registration` | `R-SECMODECOMP-NAS-MESSAGE-CONTAINER` | `8.2.26.3` |
| `ue_ds_tt_residence_time_available` | `R-PDUSESSESTREQ-UE-DS-TT-RESIDENCE-TIME` | `8.3.1.12` |
| `ue_dual_registration_emm_registered_initial_registration` | `R-REGREQ-UE-STATUS` | `8.2.6.11` |
| `ue_establishes_pdu_session_for_uas_services` | `R-PDUSESSESTREQ-SERVICE-LEVEL-AA-CONTAINER` | `8.3.1.16` |
| `ue_event_makes_ue_unavailable_for_period` | `R-REGREQ-UNAVAILABILITY-INFORMATION`, `R-DEREGREQUEORIG-UNAVAILABILITY-INFORMATION` | `8.2.12.2`, `8.2.6.40` |
| `ue_has_locally_deactivated_eps_bearer_contexts_not_notified` | `R-REGREQ-EPS-BEARER-CONTEXT-STATUS` | `8.2.6.23` |
| `ue_has_no_active_emergency_pdu_session` | `R-REGREQ-REQUESTED-PEIPS-ASSISTANCE-INFORMATION`, `R-CFGUPDCMD-UPDATED-PEIPS-ASSISTANCE-INFORMATION` | `8.2.19.33`, `8.2.6.38` |
| `ue_has_pdn_connection_or_pdu_session_to_transfer_to_visited_plmn_with_hplmn_only_snssai` | `R-REGREQ-REQUESTED-MAPPED-NSSAI` | `8.2.6.28` |
| `ue_has_stored_ue_policy_section_for_current_plmn_or_snpn` | `R-REGREQ-PAYLOAD-CONTAINER` | `8.2.6.18` |
| `ue_has_uplink_user_data_pending_or_active_mbs_sessions` | `R-REGREQ-UPLINK-DATA-STATUS` | `8.2.6.8` |
| `ue_has_uplink_user_data_pending_to_be_sent` | `R-SERVICEREQ-UPLINK-DATA-STATUS` | `8.2.16.2` |
| `ue_has_uplink_user_data_pending_to_be_sent_over_user_plane` | `R-CPSERVICEREQ-UPLINK-DATA-STATUS` | `8.2.30.8` |
| `ue_has_valid_5g_nas_security_context` | `R-REGREQ-NAS-MESSAGE-CONTAINER` | `8.2.6.21` |
| `ue_has_valid_non_current_native_5g_nas_security_context` | `R-REGREQ-NON-CURRENT-NATIVE-NAS-KEY-SET-IDENTIFIER` | `8.2.6.2` |
| `ue_holds_two_valid_native_5g_gutis_one_from_serving_plmn` | `R-REGREQ-ADDITIONAL-GUTI` | `8.2.6.12` |
| `ue_holds_valid_last_visited_registered_tai` | `R-REGREQ-LAST-VISITED-REGISTERED-TAI` | `8.2.6.6` |
| `ue_included_allowed_pdu_session_status_with_reactivatable_pdu_sessions_in_registration_request` | `R-REGACC-PDU-SESSION-REACTIVATION-RESULT` | `8.2.7.10` |
| `ue_included_allowed_pdu_session_status_with_reactivatable_pdu_sessions_in_service_request` | `R-SERVICEACC-PDU-SESSION-REACTIVATION-RESULT` | `8.2.17.3` |
| `ue_included_mico_indication_in_registration_request` | `R-REGACC-MICO-INDICATION` | `8.2.7.13` |
| `ue_included_requested_drx_parameters_in_registration_request` | `R-REGACC-NEGOTIATED-DRX-PARAMETERS` | `8.2.7.25` |
| `ue_included_requested_extended_drx_parameters_in_registration_request` | `R-REGACC-NEGOTIATED-EXTENDED-DRX-PARAMETERS` | `8.2.7.27` |
| `ue_included_requested_nb_n1_mode_drx_parameters_in_registration_request` | `R-REGACC-NEGOTIATED-NB-N1-MODE-DRX-PARAMETERS` | `8.2.7.38` |
| `ue_included_uplink_data_status_in_registration_request` | `R-REGACC-PDU-SESSION-REACTIVATION-RESULT` | `8.2.7.10` |
| `ue_included_uplink_data_status_in_service_request` | `R-SERVICEACC-PDU-SESSION-REACTIVATION-RESULT` | `8.2.17.3` |
| `ue_indicated_service_gap_control_support_in_registration_request` | `R-REGACC-T3447-VALUE` | `8.2.7.28` |
| `ue_indicates_5gsm_capability` | `R-MODREQ-5GSM-CAPABILITY` | `8.3.7.2` |
| `ue_indicates_cp_ciot_5gs_and_ethernet_header_compression_supported` | `R-PDUSESSESTREQ-ETHERNET-HEADER-COMPRESSION-CONFIGURATION` | `8.3.1.14` |
| `ue_indicates_cp_ciot_5gs_and_ip_header_compression_supported` | `R-PDUSESSESTREQ-IP-HEADER-COMPRESSION-CONFIGURATION` | `8.3.1.10` |
| `ue_indicates_error_with_mandatory_ie_in_release_command` | `R-PDUSESSRELCOMP-FIVE-GSM-CAUSE` | `8.3.15.2` |
| `ue_is_in_nb_n1_mode` | `R-REGACC-TRUNCATED-FIVE-G-S-TMSI-CONFIGURATION`, `R-CFGUPDCMD-TRUNCATED-FIVE-G-S-TMSI-CONFIGURATION` | `8.2.19.24`, `8.2.7.37` |
| `ue_is_not_in_nb_n1_mode` | `R-REGREQ-UE-RADIO-CAPABILITY-ID`, `R-REGACC-UE-RADIO-CAPABILITY-ID`, `R-REGACC-UE-RADIO-CAPABILITY-ID-DELETION-INDICATION`, `R-CFGUPDCMD-UE-RADIO-CAPABILITY-ID`, `R-CFGUPDCMD-UE-RADIO-CAPABILITY-ID-DELETION-INDICATION` | `8.2.19.21`, `8.2.19.22`, `8.2.6.27`, `8.2.7.32`, `8.2.7.33` |
| `ue_modifies_established_pdu_session_for_c2_communication` | `R-MODREQ-SERVICE-LEVEL-AA` | `8.3.7.15` |
| `ue_needs_new_ciphering_keys_for_ciphered_broadcast_assistance_data` | `R-REGREQ-ADDITIONAL-INFORMATION-REQUESTED` | `8.2.6.29` |
| `ue_needs_pdu_session_pair_id` | `R-PDUSESSESTREQ-PDU-SESSION-PAIR-ID` | `8.3.1.18` |
| `ue_needs_rsn` | `R-PDUSESSESTREQ-RSN` | `8.3.1.19` |
| `ue_needs_to_indicate_active_pdu_sessions` | `R-REGREQ-PDU-SESSION-STATUS`, `R-SERVICEREQ-PDU-SESSION-STATUS`, `R-CPSERVICEREQ-PDU-SESSION-STATUS` | `8.2.16.3`, `8.2.30.6`, `8.2.6.9` |
| `ue_needs_to_indicate_active_pdu_sessions_for_3gpp_access_over_non_3gpp_access` | `R-NOTIFICATIONRESP-PDU-SESSION-STATUS` | `8.2.24.2` |
| `ue_needs_to_indicate_requested_nssai` | `R-REGREQ-REQUESTED-NSSAI` | `8.2.6.5` |
| `ue_needs_to_indicate_ue_determined_plmn_with_disaster_condition` | `R-REGREQ-UE-DETERMINED-PLMN-WITH-DISASTER-CONDITION` | `8.2.6.37` |
| `ue_needs_to_send_non_cleartext_ies` | `R-REGREQ-NAS-MESSAGE-CONTAINER`, `R-DEREGREQUEORIG-NAS-MESSAGE-CONTAINER`, `R-SERVICEREQ-NAS-MESSAGE-CONTAINER`, `R-CPSERVICEREQ-NAS-MESSAGE-CONTAINER` | `8.2.12.3`, `8.2.16.5`, `8.2.30.9`, `8.2.6.21` |
| `ue_needs_to_send_ue_policy_container` | `R-REGREQ-PAYLOAD-CONTAINER` | `8.2.6.18` |
| `ue_needs_to_send_uplink_ciot_user_data_sms_or_location_services` | `R-CPSERVICEREQ-PAYLOAD-CONTAINER` | `8.2.30.4` |
| `ue_needs_to_send_uplink_small_data_sms_or_location_services_not_more_than_254_bytes` | `R-CPSERVICEREQ-CIOT-SMALL-DATA-CONTAINER` | `8.2.30.2` |
| `ue_needs_to_signal_ue_radio_capability_id` | `R-REGREQ-UE-RADIO-CAPABILITY-ID` | `8.2.6.27` |
| `ue_needs_to_use_or_change_extended_drx_parameters` | `R-REGREQ-REQUESTED-EXTENDED-DRX-PARAMETERS` | `8.2.6.22` |
| `ue_negotiates_ethernet_header_compression_after_s1_to_n1_change` | `R-MODREQ-ETHERNET-HEADER-COMPRESSION` | `8.3.7.13` |
| `ue_negotiates_ip_header_compression_after_s1_to_n1_change` | `R-MODREQ-IP-HEADER-COMPRESSION` | `8.3.7.12` |
| `ue_not_performing_initial_registration_for_emergency_services` | `R-REGACC-NEGOTIATED-WUS-ASSISTANCE-INFORMATION` | `8.2.7.39` |
| `ue_not_registered_for_emergency_services` | `R-REGREQ-REQUESTED-PEIPS-ASSISTANCE-INFORMATION`, `R-CFGUPDCMD-UPDATED-PEIPS-ASSISTANCE-INFORMATION` | `8.2.19.33`, `8.2.6.38` |
| `ue_not_registered_for_onboarding_services_in_snpn` | `R-PDUSESSESTACC-S-NSSAI`, `R-PDUSESSESTACC-DNN`, `R-ULNASTRANSPORT-S-NSSAI`, `R-ULNASTRANSPORT-DNN`, `R-CFGUPDCMD-ALLOWED-NSSAI`, `R-CFGUPDCMD-CONFIGURED-NSSAI` | `8.2.10.5`, `8.2.10.6`, `8.2.19.15`, `8.2.19.5`, `8.3.2.11`, `8.3.2.5` |
| `ue_not_registering_or_registered_for_onboarding_sn` | `R-REGACC-CONFIGURED-NSSAI` | `8.2.7.7` |
| `ue_performs_inter_system_change_single_registration` | `R-REGREQ-UE-STATUS`, `R-REGREQ-EPS-BEARER-CONTEXT-STATUS` | `8.2.6.11`, `8.2.6.23` |
| `ue_performs_s1_to_n1_mobility_in_idle_mode_single_registration` | `R-REGREQ-EPS-NAS-MESSAGE-CONTAINER` | `8.2.6.16` |
| `ue_provided_ethernet_header_compression_configuration_in_request` | `R-PDUSESSESTACC-ETHERNET-HEADER-COMPRESSION-CONFIGURATION` | `8.3.2.18` |
| `ue_provided_ip_header_compression_configuration_in_request` | `R-PDUSESSESTACC-IP-HEADER-COMPRESSION-CONFIGURATION` | `8.3.2.17` |
| `ue_provides_dn_auth_info_for_new_pdu_session` | `R-PDUSESSESTREQ-SM-PDU-DN-REQUEST-CONTAINER` | `8.3.1.8` |
| `ue_radio_capability_for_ngran_changed` | `R-REGREQ-FIVE-GS-UPDATE-TYPE` | `8.2.6.20` |
| `ue_request_type_is_nas_signalling_connection_release` | `R-REGREQ-PAGING-RESTRICTION` | `8.2.6.35` |
| `ue_request_type_is_nas_signalling_connection_release_or_rejection_of_paging` | `R-SERVICEREQ-PAGING-RESTRICTION`, `R-CPSERVICEREQ-PAGING-RESTRICTION` | `8.2.16.7`, `8.2.30.13` |
| `ue_requested_active_time_value_in_registration_request` | `R-REGACC-T3324-VALUE` | `8.2.7.30` |
| `ue_requested_control_plane_ciot_5gs_optimization_in_registration_request` | `R-REGACC-TRUNCATED-FIVE-G-S-TMSI-CONFIGURATION` | `8.2.7.37` |
| `ue_requested_mbs_session_join_or_leave` | `R-PDUSESSMODCMD-RECEIVED-MBS-CONTAINER` | `8.3.9.16` |
| `ue_requested_to_join_multicast_mbs_sessions` | `R-PDUSESSESTACC-RECEIVED-MBS-CONTAINER` | `8.3.2.20` |
| `ue_requests_always_on_pdu_session` | `R-MODREQ-ALWAYS-ON-REQUESTED`, `R-PDUSESSESTREQ-ALWAYS-ON-PDU-SESSION-REQUESTED` | `8.3.1.7`, `8.3.7.5` |
| `ue_requests_ciot_5gs_optimizations` | `R-REGREQ-FIVE-GS-UPDATE-TYPE` | `8.2.6.20` |
| `ue_requests_deletion_of_mapped_eps_bearer_contexts` | `R-MODREQ-MAPPED-EPS-BEARER-CONTEXTS` | `8.3.7.10` |
| `ue_requests_drx_parameters` | `R-REGREQ-REQUESTED-DRX-PARAMETERS` | `8.2.6.15` |
| `ue_requests_join_multicast_mbs_sessions` | `R-PDUSESSESTREQ-REQUESTED-MBS-CONTAINER` | `8.3.1.17` |
| `ue_requests_keep_old_non_3gpp_user_plane_resources` | `R-REGREQ-NON-3GPP-PATH-SWITCHING-INFORMATION` | `8.2.6.41` |
| `ue_requests_ladn_information` | `R-REGREQ-LADN-INDICATION` | `8.2.6.17` |
| `ue_requests_mbs_session_join_or_leave` | `R-MODREQ-REQUESTED-MBS-CONTAINER` | `8.3.7.14` |
| `ue_requests_mico_mode_and_active_time_timer` | `R-REGREQ-T3324-VALUE` | `8.2.6.24` |
| `ue_requests_nb_n1_mode_drx_parameters` | `R-REGREQ-REQUESTED-NB-N1-MODE-DRX-PARAMETERS` | `8.2.6.33` |
| `ue_requests_new_pdu_session_establishment` | `R-PDUSESSESTREQ-PDU-SESSION-TYPE` | `8.3.1.2` |
| `ue_requests_or_changes_sms_over_nas` | `R-REGREQ-FIVE-GS-UPDATE-TYPE` | `8.2.6.20` |
| `ue_requests_paging_restriction` | `R-REGREQ-PAGING-RESTRICTION`, `R-SERVICEREQ-PAGING-RESTRICTION`, `R-CPSERVICEREQ-PAGING-RESTRICTION` | `8.2.16.7`, `8.2.30.13`, `8.2.6.35` |
| `ue_requests_qos_differentiation_change_for_non_3gpp_devices` | `R-MODREQ-NON-3GPP-DEVICE-INFO` | `8.3.7.18` |
| `ue_requests_specific_qos_flow_descriptions` | `R-MODREQ-REQUESTED-QOS-FLOW-DESCRIPTIONS` | `8.3.7.8` |
| `ue_requests_specific_qos_handling` | `R-MODREQ-REQUESTED-QOS-RULES` | `8.3.7.7` |
| `ue_requests_specific_qos_handling_for_pin_pdu_session` | `R-MODREQ-NON-3GPP-DELAY-BUDGET` | `8.3.7.16` |
| `ue_requests_ssc_mode_for_new_pdu_session_with_dn` | `R-PDUSESSESTREQ-SSC-MODE` | `8.3.1.3` |
| `ue_requests_wus_assistance_information_per_clause_5_3_24` | `R-REGREQ-REQUESTED-WUS-ASSISTANCE-INFORMATION` | `8.2.6.30` |
| `ue_sends_ursp_rule_enforcement_reports` | `R-MODREQ-URSP-REPORTS`, `R-PDUSESSESTREQ-URSP-RULE-ENFORCEMENT-REPORTS` | `8.3.1.20`, `8.3.7.17` |
| `ue_set_nsag_supported_bit_in_5gmm_capability_of_registration_request` | `R-CFGUPDCMD-NSAG-INFORMATION` | `8.2.19.34` |
| `ue_set_nsag_supported_bit_in_5gmm_capability_of_registration_request_over_3gpp_access` | `R-REGACC-NSAG-INFORMATION` | `8.2.7.51` |
| `ue_set_ran_timing_reconnection_supported_bit_in_5gmm_capability_of_registration_request` | `R-REGACC-RAN-TIMING-SYNCHRONIZATION`, `R-CFGUPDCMD-RAN-TIMING-SYNCHRONIZATION` | `8.2.19.36`, `8.2.7.55` |
| `ue_set_s1_mode_supported_bit_in_5gmm_capability_of_registration_request` | `R-SECMODECMD-SELECTED-EPS-NAS-SECURITY-ALGORITHMS` | `8.2.25.4` |
| `ue_single_registration_with_n26_support` | `R-MODREQ-MAX-PACKET-FILTERS`, `R-MODREQ-ALWAYS-ON-REQUESTED`, `R-MODREQ-INTEGRITY-MAX-DATA-RATE`, `R-MODREQ-IP-HEADER-COMPRESSION` | `8.3.7.12`, `8.3.7.4`, `8.3.7.5`, `8.3.7.6` |
| `ue_supports_5g_srvcc_ngran_to_utran` | `R-REGREQ-MOBILE-STATION-CLASSMARK-2`, `R-REGREQ-SUPPORTED-CODECS` | `8.2.6.25`, `8.2.6.26` |
| `ue_supports_ciphered_broadcast_assistance_data` | `R-REGREQ-ADDITIONAL-INFORMATION-REQUESTED` | `8.2.6.29` |
| `ue_supports_control_plane_ciot_5gs_optimizations` | `R-REGACC-T3448-VALUE`, `R-SERVICEACC-T3448-VALUE`, `R-SERVICEREJ-T3448-VALUE` | `8.2.17.6`, `8.2.18.5`, `8.2.7.29` |
| `ue_supports_equivalent_snpns_and_serving_snpn_changes` | `R-REGACC-NID` | `8.2.7.53` |
| `ue_supports_extended_cag_information_list` | `R-REGACC-EXTENDED-CAG-INFORMATION-LIST`, `R-REGREJ-EXTENDED-CAG-INFORMATION-LIST`, `R-DEREGREQUETERM-EXTENDED-CAG-INFORMATION-LIST`, `R-SERVICEREJ-EXTENDED-CAG-INFORMATION-LIST`, `R-CFGUPDCMD-EXTENDED-CAG-INFORMATION-LIST` | `8.2.14.7`, `8.2.18.8`, `8.2.19.32`, `8.2.7.50`, `8.2.9.9` |
| `ue_supports_extended_rejected_nssai` | `R-REGACC-EXTENDED-REJECTED-NSSAI`, `R-REGREJ-EXTENDED-REJECTED-NSSAI`, `R-DEREGREQUETERM-EXTENDED-REJECTED-NSSAI`, `R-CFGUPDCMD-EXTENDED-REJECTED-NSSAI` | `8.2.14.6`, `8.2.19.26`, `8.2.7.40`, `8.2.9.7` |
| `ue_supports_ims_voice` | `R-REGREQ-UE-USAGE-SETTING` | `8.2.6.14` |
| `ue_supports_lp_wusps_assistance_information` | `R-REGREQ-REQUESTED-LP-WUSPS-ASSISTANCE-INFORMATION` | `8.2.6.43` |
| `ue_supports_more_than_16_packet_filters` | `R-MODREQ-MAX-PACKET-FILTERS` | `8.3.7.4` |
| `ue_supports_more_than_16_packet_filters_for_pdu_session` | `R-PDUSESSESTREQ-MAXIMUM-NUMBER-OF-SUPPORTED-PACKET-FILTERS` | `8.3.1.4` |
| `ue_supports_nr_paging_subgrouping` | `R-CFGUPDCMD-UPDATED-PEIPS-ASSISTANCE-INFORMATION` | `8.2.19.33` |
| `ue_supports_peips_assistance_information` | `R-REGREQ-REQUESTED-PEIPS-ASSISTANCE-INFORMATION` | `8.2.6.38` |
| `ue_supports_port_management_container_transfer` | `R-PDUSESSESTREQ-DS-TT-ETHERNET-PORT-MAC-ADDRESS`, `R-PDUSESSESTREQ-UE-DS-TT-RESIDENCE-TIME`, `R-PDUSESSESTREQ-PORT-MANAGEMENT-INFORMATION-CONTAINER` | `8.3.1.11`, `8.3.1.12`, `8.3.1.13` |
| `ue_supports_racs` | `R-REGREQ-UE-RADIO-CAPABILITY-ID` | `8.2.6.27` |
| `ue_supports_s1_mode` | `R-REGREQ-S1-UE-NETWORK-CAPABILITY` | `8.2.6.7` |
| `ue_supports_slice_based_n3iwf_selection_over_non_3gpp_access` | `R-REGREJ-N3IWF-IDENTIFIER` | `8.2.9.13` |
| `ue_supports_slice_based_tngf_selection_over_trusted_non_3gpp_access` | `R-REGREJ-TNAN-INFORMATION` | `8.2.9.14` |
| `ue_supports_snssai_time_validity_information` | `R-REGACC-S-NSSAI-TIME-VALIDITY-INFORMATION` | `8.2.7.58` |
| `ue_supports_uas_services_and_requests_uas_registration` | `R-REGREQ-SERVICE-LEVEL-AA-CONTAINER` | `8.2.6.35` |
| `ue_supports_wus_assistance_information` | `R-REGACC-NEGOTIATED-WUS-ASSISTANCE-INFORMATION` | `8.2.7.39` |
| `ue_transmits_protocol_data` | `R-MODREQ-EPCO`, `R-PDUSESSESTREQ-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS`, `R-PDUSESSAUTHCOMP-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS`, `R-PDUSESSMODCOMP-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS`, `R-PDUSESSMODCMDREJ-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS`, `R-PDUSESSRELREQ-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS`, `R-PDUSESSRELCOMP-EXTENDED-PROTOCOL-CONFIGURATION-OPTIONS` | `8.3.1.9`, `8.3.10.2`, `8.3.11.2`, `8.3.12.3`, `8.3.15.3`, `8.3.5.2`, `8.3.7.9` |
| `ue_uses_mapped_5g_nas_security_context_in_5gmm_connected_s1_to_n1_change` | `R-REGREQ-NON-CURRENT-NATIVE-NAS-KEY-SET-IDENTIFIER` | `8.2.6.2` |
| `ue_was_registered_in_s1_before_emm_deregistered` | `R-REGREQ-EPS-NAS-MESSAGE-CONTAINER` | `8.2.6.16` |
| `ue_wishes_to_renegotiate_ethernet_header_compression` | `R-MODREQ-ETHERNET-HEADER-COMPRESSION` | `8.3.7.13` |
| `ue_wishes_to_renegotiate_ip_header_compression` | `R-MODREQ-IP-HEADER-COMPRESSION` | `8.3.7.12` |
| `ul_nas_transport_carries_pdu_session_establishment_request_after_reactivation_requested` | `R-ULNASTRANSPORT-OLD-PDU-SESSION-ID` | `8.2.10.3` |
| `unavailability_is_not_due_to_nr_satellite_discontinuous_coverage` | `R-DEREGREQUEORIG-UNAVAILABILITY-INFORMATION` | `8.2.12.2` |
| `users_network_slicing_subscription_changed_in_udm` | `R-REGACC-NETWORK-SLICING-INDICATION`, `R-CFGUPDCMD-NETWORK-SLICING-INDICATION` | `8.2.19.14`, `8.2.7.14` |
| `uuAA_procedure_triggered_for_ue_supporting_uas_services` | `R-REGACC-SERVICE-LEVEL-AA-CONTAINER` | `8.2.7.41` |
| `valid_ladn_service_areas_exist_for_subscribed_dnns_in_current_registration_area` | `R-REGACC-LADN-INFORMATION` | `8.2.7.12` |
| `wagf_for_n5gc_device_performs_initial_registration` | `R-REGREQ-N5GC-INDICATION` | `8.2.6.32` |

## 限制

本清单证明的是 Schema 对这些 Context Key 的显式语义标注，不替代 3GPP 原文逐条法律/规范解释，也不证明所有规则均应从所有上层业务验证中删除。它只裁定：这些外部状态不属于基础 Codec Decode / Encode 必需的 wire 输入。Phase 2-E 静态扫描另行报告这些 Key 未参与 wire 结构、Length / Count、Oneof / Discriminator 或 Conditional Block 决策；两份证据应共同使用。
