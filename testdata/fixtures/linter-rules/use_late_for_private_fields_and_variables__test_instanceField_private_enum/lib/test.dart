enum E {
  a('a'),
  b('b', 'c');

  const E(this._v, [this._v2]);

  final String _v;
  final String? _v2;
}
