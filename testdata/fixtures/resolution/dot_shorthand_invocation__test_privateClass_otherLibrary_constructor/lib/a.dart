class _Private {
  _Private.named();
  _Private();
}

typedef Public = _Private;
final Public p = _Private();
