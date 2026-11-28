class C {
  final bool Function() e;

  C(bool Function()? e) : e = e ??= (() => true);
}
