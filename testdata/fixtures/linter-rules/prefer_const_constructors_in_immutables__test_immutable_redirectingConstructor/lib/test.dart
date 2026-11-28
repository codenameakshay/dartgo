import 'package:meta/meta.dart';
@immutable
class C {
  C.a();
  C.b() : this.a();
}
