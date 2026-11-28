import 'package:meta/meta.dart';

class A {
  A(Object? a);
}

final f = A(v);

@doNotStore
String get v => '';
