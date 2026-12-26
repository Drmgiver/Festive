/* SPDX-License-Identifier: GPL-3.0-only
 * Copyright (C) 2026 Festive contributors
 */
#ifndef FESTIVE_CALENDAR_H
#define FESTIVE_CALENDAR_H
/* Freestanding ISO C90 core; callers supply a civil date and a rule. */
typedef struct { int year, month, day; } festive_date;
enum festive_kind { FESTIVE_FIXED, FESTIVE_WEEKDAY, FESTIVE_EASTER, FESTIVE_DATED };
typedef struct { enum festive_kind kind; int a,b,c; } festive_rule;
int festive_valid_date(festive_date d);
int festive_weekday(festive_date d); /* Sunday=0 */
int festive_easter(int year, festive_date *out);
int festive_rule_valid(festive_rule r);
int festive_matches(festive_rule r, festive_date d);
#endif
