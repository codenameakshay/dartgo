class S {
  S({int? p1, required int p2});
}
class C extends S {
  C({super.p1, required super.p2});
}
