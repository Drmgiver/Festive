/* SPDX-License-Identifier: GPL-3.0-only
 * Copyright (C) 2026 Festive contributors
 */
#ifndef FESTIVE_PACK_H
#define FESTIVE_PACK_H
#include "calendar.h"
#define FESTIVE_LINE_MAX 1024
typedef struct { char id[64]; char name[128]; int valid_year; } festive_pack;
typedef struct { char id[64]; festive_rule rule; char title[128]; char message[512]; } festive_event;
/* Input is a writable line with trailing newlines removed. Returns 1 on success, 0 invalid. */
int festive_pack_header(char *line,festive_pack *out);
int festive_event_line(char *line,festive_event *out);
int festive_parse_date(const char *s,festive_date *out);
#endif
