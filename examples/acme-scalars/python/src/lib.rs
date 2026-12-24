//! The Python module `_native` exports the scalar functions over the example registry.

superscalar_python::export_pymodule!(_native, acme_scalars::registry);
