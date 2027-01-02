//! Node loads the scalar exports over the example registry as a .node addon.

superscalar_napi::export_napi!(acme_scalars::registry);
