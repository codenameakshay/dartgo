class B {
  B({int? i});
}

class C({super.i}) extends B {
  final int? _i;
  this : _i = i;
}
