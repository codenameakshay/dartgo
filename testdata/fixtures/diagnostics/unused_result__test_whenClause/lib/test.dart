import 'package:meta/meta.dart';

class C {
  void m(Object o) {
    if (o case String() when methodWithAnnotation()) print(o);
  }

  @useResult
  bool methodWithAnnotation() => true;
}
