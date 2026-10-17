import type { HomeDir } from "../../../link/types";
import { applyView } from "../../../query/domain/apply-view";
import type { Page, View } from "../../../query/types";
import type { Clock } from "../../../shared/domain/contracts/clock";
import type { Zone } from "../../../shared/domain/zone";
import type { IssueReader } from "../../domain/contracts/issue-reader";
import { issueList } from "../../domain/issue-list";
import type { IssueSummaryView } from "../../types";

export class ListIssues {
  readonly #reader: IssueReader;
  readonly #clock: Clock;
  readonly #zone: Zone;
  readonly #home: HomeDir;

  constructor(reader: IssueReader, clock: Clock, zone: Zone, home: HomeDir) {
    this.#reader = reader;
    this.#clock = clock;
    this.#zone = zone;
    this.#home = home;
  }

  execute(view: View = {}): Page<IssueSummaryView> {
    const applied = applyView(view, issueList, this.#zone);
    return this.#reader.list(applied, this.#zone.today(this.#clock.now()), this.#home);
  }
}
