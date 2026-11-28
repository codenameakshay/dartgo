import 'package:meta/meta.dart' show mustBeConst;

final v = 3;

final c = C(v);

extension type C(@mustBeConst int it) {}
