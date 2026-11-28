enum _Private { one, two }

typedef Public = _Private;
final Public p = _Private.one;
