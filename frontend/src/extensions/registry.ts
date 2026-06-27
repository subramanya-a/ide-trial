import RequirementsExplorerView from "./requirements/RequirementsExplorerView.vue";
import RequirementsActivityCenterView from "./requirements/RequirementsActivityCenterView.vue";
import RequirementsSidebarView from "./requirements/RequirementsSidebarView.vue";
import type { WorkbenchExtensionContribution } from "./types";

export const registeredWorkbenchExtensions: WorkbenchExtensionContribution[] = [
  {
    id: "requirements",
    displayName: "Requirements",
    activity: {
      id: "requirements.activity",
      title: "Requirements",
      order: 100,
      icon: "branch",
      leftSidebar: {
        id: "requirements.sidebar",
        title: "Requirements",
        component: RequirementsExplorerView,
      },
      center: {
        id: "requirements.center",
        title: "Gap Results",
        component: RequirementsActivityCenterView,
      },
      rightSidebar: {
        id: "requirements.inspector",
        title: "Correction",
        component: RequirementsSidebarView,
      },
    },
  },
];
