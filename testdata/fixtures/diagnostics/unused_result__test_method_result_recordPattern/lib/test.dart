import 'package:meta/meta.dart';

f() {
  g();
}

@useResult
(int, int) g() => (0, 0);
