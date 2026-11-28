enum E(int? foo) {
  v(0);

  final bar = foo != null ? foo : 0;
}
