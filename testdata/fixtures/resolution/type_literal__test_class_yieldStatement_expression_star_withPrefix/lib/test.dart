import 'dart:async';
import 'a.dart' as a;
Stream<Type> f() async* {
  yield* a.C;
}
