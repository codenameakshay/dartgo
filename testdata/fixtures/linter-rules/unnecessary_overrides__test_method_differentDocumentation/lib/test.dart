class C {
  num get g => 7;
}
class E extends C {
  /// Text.
  @override
  num get g => super.g;
}
