mixin _Private {
  static int instance() => 0;
}

class C with _Private {}
typedef Public = _Private;
final Public p = C();
