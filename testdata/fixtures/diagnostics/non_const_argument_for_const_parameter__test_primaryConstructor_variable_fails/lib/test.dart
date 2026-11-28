import 'package:meta/meta.dart' show mustBeConst;

final f = 3;
final c = C(f);

class C(@mustBeConst int i);
