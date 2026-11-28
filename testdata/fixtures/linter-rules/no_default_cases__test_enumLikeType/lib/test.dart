class C {
  final int i;
  const C._(this.i);

  static const a = C._(1);
  static const b = C._(2);
  static const c = C._(3);
}

void f(C c) {
  switch (c) {
    case C.a :
      print('a');
      break;
    default:
      print('default');
  }
}
