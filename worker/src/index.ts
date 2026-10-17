import { createApp } from "./http/app";
import { ConsoleLogger } from "./shared/infrastructure/console-logger";

export { Workspace } from "./workspace/workspace";

export default createApp(new ConsoleLogger()) satisfies ExportedHandler<Env>;
