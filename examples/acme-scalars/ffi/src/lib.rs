//! The C entry points of superscalar.h over the example registry. A C
//! consumer includes the generic header and links this archive.

superscalar_ffi::export_c_abi!(acme_scalars::registry);
