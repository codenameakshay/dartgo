import 'dart:async';
abstract class C {
  FutureOr<void>? m();
}

class D implements C {
  @override
  Null m() {}
}
