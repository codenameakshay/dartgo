class B {
  B({int? i});
}

class C extends B {
  final int? _i;
  C({super.i}) : _i = i;
}
