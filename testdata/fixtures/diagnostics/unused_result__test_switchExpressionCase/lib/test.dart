import 'package:meta/meta.dart';

class C {
  bool m(Object o) {
    return switch (o) {
      String() => methodWithAnnotation(),
      _ => false,
    };
  }

  @useResult
  bool methodWithAnnotation() => true;
}
