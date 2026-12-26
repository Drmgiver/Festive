/* SPDX-License-Identifier: GPL-3.0-only
 * Copyright (C) 2026 Festive contributors
 */
/* Baseline hosted ISO C90 port: no GUI, network, threads or platform headers. */
#include <stdio.h>
#include <string.h>
#include <time.h>
#include "pack.h"
static int get_line(FILE *f,char *line){
 size_t n;int c;
 if(!fgets(line,FESTIVE_LINE_MAX,f))return ferror(f)?-1:0;
 n=strlen(line);
 if(n&&line[n-1]=='\n')line[--n]=0;
 else if(!feof(f)){c=fgetc(f);if(c!=EOF){while(c!='\n'&&c!=EOF)c=fgetc(f);return -1;}}
 if(n&&line[n-1]=='\r')line[--n]=0;
 return 1;
}
static int scan(const char *path,festive_date day,int emit){
 FILE *f=fopen(path,"rb");char line[FESTIVE_LINE_MAX];festive_pack p;festive_event e;int r,rows=0;
 if(!f){fprintf(stderr,"Unable to open %s\n",path);return 0;}
 if(get_line(f,line)!=1||!festive_pack_header(line,&p)){fprintf(stderr,"Invalid pack header: %s\n",path);fclose(f);return 0;}
 while((r=get_line(f,line))==1){
  if(!*line||*line=='#')continue;
  if(!festive_event_line(line,&e)||(p.valid_year&&e.rule.kind==FESTIVE_DATED&&e.rule.a!=p.valid_year)||++rows>366){r=-1;break;}
  if(emit&&(!p.valid_year||p.valid_year==day.year)&&festive_matches(e.rule,day))printf("%s\t%s\t%s\t%s\n",p.id,e.id,e.title,e.message);
 }
 if(r<0||!rows){fprintf(stderr,"Invalid pack rules: %s\n",path);fclose(f);return 0;}
 if(emit&&p.valid_year&&p.valid_year!=day.year)fprintf(stderr,"Pack %s is for %d only; update it.\n",p.id,p.valid_year);
 fclose(f);return 1;
}
int main(int argc,char **argv){
 festive_date d;time_t now;struct tm *tm;int i;
 if(argc<3||strcmp(argv[1],"--help")==0){printf("Festive portable calendar\nUsage: festive-calendar today|YYYY-MM-DD PACK [PACK...]\nPrints matching pack ID, event ID, title and message as TSV.\n");return argc<3?2:0;}
 if(strcmp(argv[1],"today")==0){
  now=time(NULL);tm=localtime(&now);if(!tm){fprintf(stderr,"Local date unavailable\n");return 2;}
  d.year=tm->tm_year+1900;d.month=tm->tm_mon+1;d.day=tm->tm_mday;
 }else if(!festive_parse_date(argv[1],&d)){fprintf(stderr,"Invalid date\n");return 2;}
 if(!festive_valid_date(d)){fprintf(stderr,"Invalid local date\n");return 2;}
 for(i=2;i<argc;i++)if(!scan(argv[i],d,0))return 1;
 for(i=2;i<argc;i++)if(!scan(argv[i],d,1))return 1;
 return ferror(stdout)?1:0;
}
