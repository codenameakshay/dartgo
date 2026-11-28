import 'package:meta/meta.dart';

f() {
  var (x, y) = g();
  print('$x$y');
}

@useResult
(int, int) g() => (0, 0);
