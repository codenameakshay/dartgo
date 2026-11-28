class _Private {
  static _Private instance() => _Private();
}

typedef Public = _Private;
final Public p = _Private();
