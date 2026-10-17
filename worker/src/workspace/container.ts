import { registerComments } from "../comment/provider";
import { registerHistory } from "../history/provider";
import { registerIssues } from "../issue/provider";
import { registerLabels } from "../label/provider";
import { registerLinks } from "../link/provider";
import { registerProjects } from "../project/provider";
import { registerRelations } from "../relation/provider";
import { Container } from "../shared/infrastructure/container";
import { registerShared } from "../shared/provider";

// buildContainer is the composition root: every binding, one provider per
// feature, built once per Durable Object.
export function buildContainer(storage: DurableObjectStorage, timeZone = "", home = ""): Container {
  const c = new Container();
  registerShared(c, storage, timeZone);
  registerLinks(c, home);
  registerHistory(c);
  registerProjects(c);
  registerIssues(c);
  registerLabels(c);
  registerComments(c);
  registerRelations(c);
  return c;
}
