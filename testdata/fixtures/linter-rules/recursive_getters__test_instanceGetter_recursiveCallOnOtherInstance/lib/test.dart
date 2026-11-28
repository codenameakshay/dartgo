class C {
  C? _parent;
  C? get ancestor => _parent?.ancestor;
}
