use std::fs;
use std::io;
use std::path::Path;
use std::path::PathBuf;

use prost::Message;

pub use crate::builtin::Builtins;
pub use crate::label::Label;
pub use crate::label::ParseError;

pub mod attr;
pub mod build_language;
pub mod client;
pub mod env;
pub mod label;

#[cfg(bazel)]
pub mod builtin {
    pub use builtin_proto::builtin::*;
}

#[cfg(not(bazel))]
pub mod builtin {
    include!(concat!(env!("OUT_DIR"), "/builtin.rs"));
}

#[cfg(bazel)]
pub mod build {
    pub use build_proto::blaze_query::*;
}

#[cfg(not(bazel))]
pub mod build {
    include!(concat!(env!("OUT_DIR"), "/blaze_query.rs"));
}

pub const BUILTINS_TYPES_DENY_LIST: &[&str] = &[
    "Attribute",
    "bool",
    "bytes",
    "builtin_function_or_method",
    "dict",
    "float",
    "function",
    "int",
    "list",
    "range",
    "string",
    "struct",
    "Target",
    "tuple",
    "None",
    "NoneType",
];

pub const BUILTINS_VALUES_DENY_LIST: &[&str] = &[
    "False",
    "True",
    "None",
    "abs",
    "all",
    "any",
    "bool",
    "dict",
    "dir",
    "enumerate",
    "fail",
    "float",
    "getattr",
    "hasattr",
    "hash",
    "int",
    "len",
    "list",
    "max",
    "min",
    "print",
    "range",
    "repr",
    "reversed",
    "sorted",
    "str",
    "tuple",
    "type",
    "zip",
];

pub const KNOWN_PROVIDER_TYPES: &[&str] = &[
    "AnalysisTestResultInfo",
    "AndroidNeverLinkLibrariesProvider",
    "ApkInfo",
    "BaselineProfileProvider",
    "CcInfo",
    "CcToolchainConfigInfo",
    "CcToolchainInfo",
    "ConstraintSettingInfo",
    "ConstraintValueInfo",
    "DebugPackageInfo",
    "DefaultInfo",
    "ExecutionInfo",
    "FeatureFlagInfo",
    "FilesToRunProvider",
    "GeneratedExtensionRegistryProvider",
    "IncompatiblePlatformProvider",
    "InstrumentedFilesInfo",
    "java_compilation_info",
    "java_output_jars",
    "JavaRuntimeInfo",
    "JavaToolchainInfo",
    "ObjcProvider",
    "OutputGroupInfo",
    "PackageSpecificationInfo",
    "PlatformInfo",
    "ProguardSpecProvider",
    "ProtoRegistryProvider",
    "PyInfo",
    "PyRuntimeInfo",
    "RunEnvironmentInfo",
    "TemplateVariableInfo",
    "ToolchainInfo",
    "ToolchainTypeInfo",
];

#[derive(Clone, Debug, PartialEq, Eq, Hash)]
pub enum APIContext {
    Bzl,
    Build,
    Module,
    Repo,
    Workspace,
    Prelude,
    Cquery,
    Vendor,
}

pub fn load_builtins(path: impl AsRef<Path>) -> anyhow::Result<Builtins> {
    let data = fs::read(path)?;
    decode_builtins(&data)
}

pub fn decode_builtins(data: &[u8]) -> anyhow::Result<Builtins> {
    let builtins = Builtins::decode(data)?;
    Ok(builtins)
}

pub fn resolve_workspace(from: impl AsRef<Path>) -> io::Result<Option<(PathBuf, PathBuf)>> {
    let mut package: Option<PathBuf> = None;
    for ancestor in from
        .as_ref()
        .ancestors()
        .filter(|ancestor| ancestor.is_dir())
    {
        for entry in fs::read_dir(ancestor)? {
            match entry
                .ok()
                .map(|entry| entry.file_name())
                .as_ref()
                .and_then(|file_name| file_name.to_str())
            {
                Some("WORKSPACE" | "WORKSPACE.bazel" | "MODULE.bazel" | "REPO.bazel") => {
                    return Ok(Some((
                        ancestor.to_path_buf(),
                        package.unwrap_or_else(|| ancestor.to_path_buf()),
                    )));
                }
                Some("BUILD" | "BUILD.bazel") => {
                    package.get_or_insert(ancestor.to_path_buf());
                }
                _ => {}
            }
        }
    }

    Ok(None)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::builtin::Callable;
    use crate::builtin::Param;
    use crate::builtin::Type;
    use crate::builtin::Value;

    /// Verify that the Go starpls-gen tool's protobuf output can be decoded
    /// by prost's Builtins::decode(). This file is produced by the Go
    /// starpls-gen tool (tmp/breakfix-workflows/tools/starpls-gen/).
    ///
    /// Skipped under bazel (sandbox can't reach tmp/) and when the file
    /// doesn't exist. Run with: cargo test -p starpls_bazel
    #[test]
    #[cfg_attr(bazel, ignore)]
    fn decode_maestro_builtins_pb() {
        let pb_path = concat!(
            env!("CARGO_MANIFEST_DIR"),
            "/../../tmp/breakfix-workflows/tools/starpls-gen/builtins.pb"
        );
        let data = match fs::read(pb_path) {
            Ok(d) => d,
            Err(_) => {
                eprintln!("Skipping: builtins.pb not found at {pb_path}");
                return;
            }
        };
        let builtins = decode_builtins(&data).expect("prost should decode Go-generated protobuf");

        assert!(!builtins.r#type.is_empty(), "should have at least one type");
        assert!(
            !builtins.global.is_empty(),
            "should have at least one global"
        );

        for typ in &builtins.r#type {
            assert!(!typ.name.is_empty(), "type name should not be empty");
        }
        for global in &builtins.global {
            assert!(!global.name.is_empty(), "global name should not be empty");
        }

        // Named modules appear as both a Type and a global Value
        let type_names: Vec<&str> = builtins.r#type.iter().map(|t| t.name.as_str()).collect();
        let has_module = builtins.global.iter().any(|g| {
            type_names.contains(&g.name.as_str()) && g.r#type == g.name && g.callable.is_none()
        });
        assert!(has_module, "should find at least one named module global");

        // Callable globals exist with return types
        let has_callable = builtins.global.iter().any(|g| {
            g.callable
                .as_ref()
                .is_some_and(|c| !c.return_type.is_empty())
        });
        assert!(has_callable, "should have at least one callable global");

        // Type methods exist with params
        let has_method = builtins.r#type.iter().any(|t| {
            t.field.iter().any(|f| {
                f.callable
                    .as_ref()
                    .is_some_and(|c| !c.return_type.is_empty())
            })
        });
        assert!(has_method, "should have at least one type method");

        eprintln!(
            "Decoded Maestro builtins.pb: {} types, {} globals",
            builtins.r#type.len(),
            builtins.global.len()
        );
    }

    /// Verify wire format compatibility by encoding a Builtins message that
    /// mirrors the Go starpls-gen tool's output structure, then decoding it.
    /// This always runs (no external file dependency).
    #[test]
    fn roundtrip_custom_builtins_wire_format() {
        // Build a Builtins matching starpls-gen's output pattern:
        // - Named module "command" as Type with method fields + global ref
        // - Return type "command.Result" as separate Type
        // - Builtin global function "print"
        let builtins = Builtins {
            r#type: vec![
                Type {
                    name: "command".into(),
                    doc: "Command module".into(),
                    field: vec![
                        Value {
                            name: "execute".into(),
                            callable: Some(Callable {
                                param: vec![
                                    Param {
                                        name: "node_id".into(),
                                        r#type: "string".into(),
                                        doc: "Target node".into(),
                                        is_mandatory: true,
                                        ..Default::default()
                                    },
                                    Param {
                                        name: "timeout".into(),
                                        r#type: "int".into(),
                                        doc: "Timeout".into(),
                                        is_mandatory: false,
                                        ..Default::default()
                                    },
                                ],
                                return_type: "command.Result".into(),
                            }),
                            ..Default::default()
                        },
                        Value {
                            name: "MAX_RETRIES".into(),
                            r#type: "int".into(),
                            doc: "Max retries".into(),
                            ..Default::default()
                        },
                    ],
                },
                Type {
                    name: "command.Result".into(),
                    doc: "Command result".into(),
                    field: vec![
                        Value {
                            name: "exit_code".into(),
                            r#type: "int".into(),
                            ..Default::default()
                        },
                        Value {
                            name: "stdout".into(),
                            r#type: "string".into(),
                            ..Default::default()
                        },
                    ],
                },
            ],
            global: vec![
                Value {
                    name: "command".into(),
                    r#type: "command".into(),
                    doc: "Command module".into(),
                    ..Default::default()
                },
                Value {
                    name: "print".into(),
                    doc: "Print values".into(),
                    callable: Some(Callable {
                        param: vec![Param {
                            name: "args".into(),
                            r#type: "any".into(),
                            is_mandatory: true,
                            ..Default::default()
                        }],
                        return_type: "None".into(),
                    }),
                    ..Default::default()
                },
            ],
        };

        // Encode with prost
        let mut buf = Vec::new();
        builtins.encode(&mut buf).expect("prost encode should work");
        assert!(!buf.is_empty());

        // Decode back
        let decoded = decode_builtins(&buf).expect("prost should decode its own output");
        assert_eq!(decoded.r#type.len(), 2);
        assert_eq!(decoded.global.len(), 2);
        assert_eq!(decoded.r#type[0].name, "command");
        assert_eq!(decoded.r#type[0].field.len(), 2);
        assert_eq!(decoded.r#type[1].name, "command.Result");
        assert_eq!(decoded.global[0].name, "command");
        assert_eq!(decoded.global[0].r#type, "command");
        assert!(decoded.global[0].callable.is_none());
        assert_eq!(decoded.global[1].name, "print");
        let print_callable = decoded.global[1].callable.as_ref().unwrap();
        assert_eq!(print_callable.return_type, "None");
        assert_eq!(print_callable.param.len(), 1);
        assert!(print_callable.param[0].is_mandatory);

        // Verify method callable
        let execute = &decoded.r#type[0].field[0];
        assert_eq!(execute.name, "execute");
        let exec_callable = execute.callable.as_ref().unwrap();
        assert_eq!(exec_callable.return_type, "command.Result");
        assert_eq!(exec_callable.param.len(), 2);
        assert!(exec_callable.param[0].is_mandatory);
        assert!(!exec_callable.param[1].is_mandatory);

        // Constant field is NOT callable
        let max_retries = &decoded.r#type[0].field[1];
        assert_eq!(max_retries.name, "MAX_RETRIES");
        assert!(max_retries.callable.is_none());
    }
}
