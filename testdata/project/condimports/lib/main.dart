import 'stub.dart'
    if (dart.library.html) 'web.dart'
    if (dart.library.io) 'io.dart';
export 'src/e_stub.dart' if (feature == 'x') 'src/e_x.dart' if (feature == 'y') 'src/e_y.dart';
import 'missing_primary.dart' if (dart.library.io) 'io.dart';
import 'a.dart' if (dart.library.io) 'does_not_exist.dart';
import 'b.dart' if (flag) 'b_flag.dart' if (dart.library.io == 'false') 'b_false.dart';
import 'c.dart' if (dart.library.io == "true") 'c_io.dart';
import 'd.dart' if (dart.library.io) 'package:cond/d_pkg.dart' if (dart.library.io) 'unreached.dart';
import 'e.dart' if (dart.library.io) '${x}.dart';
import 'f.dart' if (dart.library.io) 'package:nope/f.dart';
